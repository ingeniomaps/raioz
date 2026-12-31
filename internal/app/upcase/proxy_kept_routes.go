package upcase

import (
	"context"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/state"
)

const hostGatewayTarget = "host.docker.internal"

// omittedNames lists what the config declares and this run leaves out.
func omittedNames(declared, selected *models.Deps) []string {
	var names []string
	for name := range declared.Services {
		if _, ok := selected.Services[name]; !ok {
			names = append(names, name)
		}
	}
	for name := range declared.Infra {
		if _, ok := selected.Infra[name]; !ok {
			names = append(names, name)
		}
	}
	return names
}

// keepOmittedRoutes adds back the routes an earlier `up` wrote for what this
// one leaves out and still runs. Routes are rewritten whole, so without this
// a partial `up` takes the URL away from a live service.
func (uc *UseCase) keepOmittedRoutes(
	ctx context.Context, lookup naming.ContainerLookup, deps *models.Deps,
	current []interfaces.ProxyRoute, networkName string,
) {
	if len(deps.Omitted) == 0 {
		return
	}
	taken := make(map[string]bool)
	for _, r := range current {
		for _, h := range append([]string{r.Hostname}, r.Aliases...) {
			taken[h] = true
		}
	}
	for _, r := range uc.deps.ProxyManager.PersistedRoutes(networkName) {
		if !slices.Contains(deps.Omitted, r.ServiceName) {
			continue
		}
		// Caddy rejects a config that declares a hostname twice.
		if slices.ContainsFunc(append([]string{r.Hostname}, r.Aliases...),
			func(h string) bool { return taken[h] }) {
			continue
		}
		if !uc.routeAlive(ctx, lookup, deps, r) {
			continue
		}
		if err := uc.deps.ProxyManager.AddRoute(ctx, r); err != nil {
			logging.WarnWithContext(ctx, "Failed to keep proxy route",
				"service", r.ServiceName, "error", err.Error())
		}
	}
}

// routeAlive reports whether what a route points at still runs. A probe that
// fails counts as alive: only proof of death drops a route (ADR-005).
func (uc *UseCase) routeAlive(
	ctx context.Context, lookup naming.ContainerLookup, deps *models.Deps, r interfaces.ProxyRoute,
) bool {
	target, _, _ := strings.Cut(r.Target, ":")
	if target == hostGatewayTarget {
		return hostRouteAlive(ctx, deps.ProjectRoot, r)
	}
	// A compose service is reached by an alias, so its containers are only
	// found by label; a launcher's have no labels and answer by name.
	names := append(lookup.FindByLabels(ctx, map[string]string{
		naming.LabelManaged: "true",
		naming.LabelProject: deps.Project.Name,
		naming.LabelService: r.ServiceName,
	}), target)
	for _, name := range names {
		status, err := uc.deps.DockerRunner.GetContainerStatusByName(ctx, name)
		if err != nil {
			return true
		}
		if status != "" && status != "exited" && status != "dead" && status != "created" {
			return true
		}
	}
	return false
}

// hostRouteAlive asks for the recorded process first and then for the port,
// which is all a launcher that already exited leaves behind.
func hostRouteAlive(ctx context.Context, projectDir string, r interfaces.ProxyRoute) bool {
	localState, err := state.LoadLocalState(projectDir)
	if err != nil {
		return true
	}
	if localState != nil {
		if pid := localState.HostPIDs[r.ServiceName]; pid > 0 && isProcessAlive(pid) {
			return true
		}
	}
	if r.Port <= 0 {
		return false
	}
	dialer := net.Dialer{Timeout: 500 * time.Millisecond}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(r.Port)))
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
