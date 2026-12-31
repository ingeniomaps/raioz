// Step 3 of processOrchestration: bring up the project's own services.

package upcase

import (
	"context"
	"time"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/output"
)

// serviceDispatcher is the slice of orchestrate.Dispatcher the up flow uses.
// Depending on the port rather than the concrete type keeps this file and
// host_lifecycle.go off the app→infra import list (ADR-012/ADR-029).
type serviceDispatcher interface {
	Start(ctx context.Context, svc interfaces.ServiceContext) error
	GetHostPID(serviceName string) int
	GetHostConfig(serviceName string) string
	AdoptHostPID(serviceName string, pid int)
}

// startServicesParams carries the state the earlier steps already computed.
type startServicesParams struct {
	deps         *models.Deps
	detections   DetectionMap
	serviceNames []string
	endpoints    map[string]interfaces.ServiceEndpoint
	portAllocs   *PortAllocResult
	dispatcher   serviceDispatcher
	networkName  string
	projectDir   string
	deferredDeps []string
}

// startServices starts every service in order, stopping at the first failure.
// Services already up are left running — tearing down a warm stack over one
// late failure would throw away expensive work — so their PIDs are handed to
// the state file on the way out (see savePartialHostPIDs).
func (uc *UseCase) startServices(ctx context.Context, p startServicesParams) error {
	if len(p.serviceNames) == 0 {
		return nil
	}

	output.PrintProgress(i18n.T("up.starting_services", len(p.serviceNames)))
	svcStart := time.Now()
	started := make([]string, 0, len(p.serviceNames))

	for _, name := range p.serviceNames {
		svc := p.deps.Services[name]
		detection := p.detections[name]

		if uc.keepsRunning(ctx, p, name) {
			p.dispatcher.AdoptHostPID(name, runningHostPID(p.portAllocs, name))
			started = append(started, name)
			output.PrintSuccess(i18n.T("up.service_already_running", name, string(detection.Runtime)))
			continue
		}

		svcCtx := uc.buildStartContext(name, svc, detection, p)

		if err := p.dispatcher.Start(ctx, svcCtx); err != nil {
			recordRequested(p.projectDir, p.deps)
			savePartialHostPIDs(p.projectDir, p.deps.Project.Name, p.deps.Workspace,
				p.networkName, p.dispatcher, started, p.detections, p.deferredDeps)
			return errors.ServiceStartFailed(name, string(detection.Runtime), err)
		}

		// The build may have revealed a port only the image declares; the
		// services that start after this one are handed it.
		if ep, ok := p.endpoints[name]; ok && detection.Runtime == models.RuntimeDockerfile {
			applyDockerfileServicePort(ctx, &ep, p.deps.Project.Name, name, svc, detection)
			p.endpoints[name] = ep
		}

		started = append(started, name)
		output.PrintSuccess(name + " (" + string(detection.Runtime) + ")")
	}

	logging.InfoWithContext(ctx, "Services started",
		"count", len(p.serviceNames),
		"duration_ms", time.Since(svcStart).Milliseconds())
	output.PrintProgressDone(i18n.T("up.services_started", len(p.serviceNames)))
	return nil
}

// buildStartContext assembles the ServiceContext handed to the runner:
// discovery env vars, the allocator's port, and the yaml-level overrides.
func (uc *UseCase) buildStartContext(
	name string,
	svc models.Service,
	detection models.DetectResult,
	p startServicesParams,
) interfaces.ServiceContext {
	envVars := computedServiceEnv(
		uc.deps.DiscoveryManager, name, detection, p.endpoints, p.deps.Proxy, p.portAllocs,
	)

	svcCtx := buildServiceContext(
		name, detection, p.networkName,
		envVars,
		servicePorts(svc),
		svc.GetDependsOn(),
		naming.Container(p.deps.Project.Name, name),
		svc.Source.Path,
		p.deps.Project.Name,
	)

	// Propagate custom stop command (from `stop:` in raioz.yaml) so the
	// runner can use it instead of SIGTERMing the PID.
	if svc.Commands != nil && svc.Commands.Down != "" {
		svcCtx.StopCommand = svc.Commands.Down
	}
	// ADR-025: needed for HostRunner's launcher-container wait.
	if svc.ProxyOverride != nil {
		svcCtx.ProxyTarget = svc.ProxyOverride.Target
	}
	svcCtx.Resources = serviceResources(svc, detection)
	svcCtx.HostPort = svc.Port

	// Pass the service's own `env:` (inline vars + --env-file) to the
	// runner; mirrors the deps path in orchestration.go.
	applyServiceEnv(&svcCtx, svc.Env, p.projectDir)
	stampServiceConfig(&svcCtx, svc.Env, p.projectDir)

	return svcCtx
}

// runningHostPID returns the PID of a host service this run adopts rather
// than starts, 0 when it has to be started.
func runningHostPID(portAllocs *PortAllocResult, name string) int {
	if portAllocs == nil {
		return 0
	}
	return portAllocs.RunningHost[name]
}
