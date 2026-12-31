package app

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	"raioz/internal/app/upcase"
	"raioz/internal/config"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/host"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/output"
	"raioz/internal/state"
)

// HealthOptions holds options for the health use case
type HealthOptions struct {
	ConfigPath string
}

// HealthUseCase answers one question — is this project healthy — and
// answers it with an exit code so a script can act on it.
//
// It used to run the project's `commands.health`, a field only
// `.raioz.json` could declare. With that format hard-erroring since
// ADR-038 the command could only ever report "not healthy", including
// over a stack that was entirely up. What it reports now comes from the
// same probes `raioz status` reads, plus the `health:` endpoint a service
// declares — which is the user's own definition of healthy and therefore
// outranks the rest.
type HealthUseCase struct {
	deps *Dependencies
}

// NewHealthUseCase creates a new HealthUseCase
func NewHealthUseCase(deps *Dependencies) *HealthUseCase {
	return &HealthUseCase{deps: deps}
}

// healthVerdict is one line of the report.
type healthVerdict struct {
	name    string
	kind    string // "service" or "dependency"
	status  string
	healthy bool
	leftOut bool   // stopped, and nobody asked for it
	detail  string // endpoint probed, restart count — whatever earned the verdict
}

// statusUnhealthy is a declared endpoint that did not answer.
const statusUnhealthy = "unhealthy"

// healthEndpointProbe is the HTTP probe the use case consults. Package var
// so tests answer without binding a socket.
var healthEndpointProbe = host.ProbeHTTP

// Execute runs the health use case.
func (uc *HealthUseCase) Execute(ctx context.Context, opts HealthOptions) error {
	ctx = logging.WithRequestID(ctx)
	ctx = logging.WithOperation(ctx, "raioz health")

	proj := ResolveYAMLProject(uc.deps, opts.ConfigPath)
	if proj == nil {
		return noProjectError(uc.deps, opts.ConfigPath)
	}

	return uc.reportHealth(ctx, proj)
}

// reportHealth prints one verdict per declared item and returns an error
// when any of them is not healthy, so `raioz health` exits non-zero and a
// script can branch on it.
func (uc *HealthUseCase) reportHealth(ctx context.Context, proj *YAMLProject) error {
	verdicts := uc.collectHealth(ctx, proj)
	if len(verdicts) == 0 {
		output.PrintInfo(i18n.T("health.nothing_declared"))
		return nil
	}

	unhealthy, judged := 0, 0
	for _, v := range verdicts {
		line := fmt.Sprintf("    %-18s %-12s %s", v.name, v.kind, v.status)
		if v.detail != "" {
			line += "  " + v.detail
		}
		if v.leftOut {
			output.PrintInfo("     " + line + "  " + i18n.T("health.left_out"))
			continue
		}
		judged++
		if v.healthy {
			output.PrintSuccess(line)
			continue
		}
		unhealthy++
		output.PrintWarning(line)
	}

	if unhealthy == 0 {
		output.PrintSuccess(i18n.T("health.all_healthy", judged))
		return nil
	}
	return errors.New(
		errors.ErrCodeUnhealthy,
		i18n.T("health.some_unhealthy", unhealthy, judged),
	).WithSuggestion(i18n.T("health.some_unhealthy_suggestion"))
}

// collectHealth builds one verdict per declared dependency and service,
// dependencies first, each group in name order so two runs are comparable.
func (uc *HealthUseCase) collectHealth(ctx context.Context, proj *YAMLProject) []healthVerdict {
	var out []healthVerdict

	projectDir, _ := filepath.Abs(filepath.Dir(proj.ConfigPath))
	localState, _ := state.LoadLocalState(projectDir)

	for _, name := range sortedKeysInfra(proj.Deps.Infra) {
		if dep, owned := siblingOwnedDependency(name, proj.Deps.Infra[name], projectDir, localState); owned {
			out = append(out, healthVerdict{
				name: name, kind: "dependency", status: dep.Status,
				healthy: dep.Status == statusRunning, detail: dep.Image,
			})
			continue
		}
		if dep, onHost := hostDevDependency(name, proj.Deps.Infra[name], localState); onHost {
			out = append(out, healthVerdict{
				name: name, kind: "dependency", status: dep.Status, healthy: true,
				detail: fmt.Sprintf("pid:%d", localState.HostPIDs[name]),
			})
			continue
		}
		st := proj.ContainerState(ctx, name)
		v := healthVerdict{
			name:    name,
			kind:    "dependency",
			status:  st.Status,
			healthy: st.Status == statusRunning,
		}
		if st.Restarts > 0 {
			v.detail = fmt.Sprintf("restarts:%d", st.Restarts)
			// A container that keeps dying is not healthy however the
			// sample happened to land — see ContainerState.
			v.healthy = false
		}
		out = append(out, v)
	}

	for _, name := range sortedKeysServices(proj.Deps.Services) {
		out = append(out, uc.serviceVerdict(ctx, proj, name, proj.Deps.Services[name], localState))
	}
	for i := range out {
		v := &out[i]
		if localState == nil || !localState.LeftOut(v.name) {
			continue
		}
		// One that runs anyway is judged like the rest, and a silent
		// endpoint does not tell a stopped service from a broken one.
		if v.status == statusUnhealthy && !runsAnyway(ctx, proj, v.name, localState) {
			v.status = statusStopped
		}
		v.leftOut = v.status == statusStopped
	}
	return out
}

// runsAnyway reports whether something of the service is up: its process,
// its container, or the one its `proxy.target` names.
func runsAnyway(ctx context.Context, proj *YAMLProject, name string, localState *models.LocalState) bool {
	if pid := localState.HostPIDs[name]; pid > 0 && isHostProcessAlive(pid) {
		return true
	}
	if o := proj.Deps.Services[name].ProxyOverride; o != nil && o.Target != "" {
		if st, ok := dockerStateProbe(ctx, o.Target); ok && st.Status != statusStopped {
			return true
		}
	}
	return proj.ContainerState(ctx, name).Status != statusStopped
}

// serviceVerdict resolves one service, strongest signal first.
func (uc *HealthUseCase) serviceVerdict(
	ctx context.Context, proj *YAMLProject, name string, svc models.Service, localState *models.LocalState,
) healthVerdict {
	v := healthVerdict{name: name, kind: "service", status: statusStopped}

	// The declared endpoint wins: the user wrote it to say what healthy
	// means for this service, and no inference beats that.
	containerPort := upcase.ContainerHealthPort(svc)
	if svc.HealthEndpoint != "" && (svc.Port > 0 || containerPort > 0) {
		ok := false
		if svc.Port > 0 {
			v.detail = host.HealthURL(svc.Port, svc.HealthEndpoint)
			ok = healthEndpointProbe(ctx, v.detail)
		}
		if !ok && containerPort > 0 {
			// A container that publishes no host port answers on its own
			// address, not on loopback.
			alt := upcase.ContainerHealthURL(ctx, proj.ProjectName, name, svc, serviceContainerIP, containerIPByName)
			if alt != "" {
				if ok = healthEndpointProbe(ctx, alt); ok || v.detail == "" {
					v.detail = alt
				}
			}
		}
		if ok {
			v.status, v.healthy = "healthy", true
			return v
		}
		if v.detail != "" {
			v.status = statusUnhealthy
			return v
		}
		// No address to ask yet (the container is not there): fall back
		// to what the runtime says below.
	}

	if svc.ProxyOverride != nil && svc.ProxyOverride.Target != "" {
		if st, ok := dockerStateProbe(ctx, svc.ProxyOverride.Target); ok {
			v.status = st.Status
			v.healthy = st.Status == statusRunning && st.Restarts == 0
			if st.Restarts > 0 {
				v.detail = fmt.Sprintf("restarts:%d", st.Restarts)
			}
			return v
		}
	}

	if det := config.ResolveServiceDetection(svc, svc.Source.Path); det.IsDocker() {
		// A compose / Dockerfile service has no PID to look at.
		st := proj.ContainerState(ctx, name)
		v.status = st.Status
		v.healthy = st.Status == statusRunning && st.Restarts == 0
		if st.Restarts > 0 {
			v.detail = fmt.Sprintf("restarts:%d", st.Restarts)
		}
		return v
	}

	if localState != nil {
		if pid, ok := localState.HostPIDs[name]; ok && pid > 0 && isHostProcessAlive(pid) {
			v.status = hostServiceStatus(ctx, svc.Port)
			v.healthy = v.status == statusRunning
			v.detail = fmt.Sprintf("pid:%d", pid)
		}
	}
	if svc.HealthEndpoint != "" && svc.Port <= 0 {
		v.detail = i18n.T("health.endpoint_needs_port")
	}
	return v
}

func sortedKeysInfra(m map[string]models.InfraEntry) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysServices(m map[string]models.Service) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
