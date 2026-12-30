package upcase

import (
	"context"
	"strconv"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/logging"
	"raioz/internal/naming"
)

// computedServiceEnv returns the vars raioz works out for a service: the
// discovery set, plus PORT for host runtimes so frameworks honoring $PORT
// (Next.js, Vite, Django, ...) bind the allocator's pick. Docker services
// get their port through the published config instead.
func computedServiceEnv(
	dm interfaces.DiscoveryManager,
	name string,
	detection models.DetectResult,
	endpoints map[string]interfaces.ServiceEndpoint,
	proxyEnabled bool,
	portAllocs *PortAllocResult,
) map[string]string {
	envVars := make(map[string]string)
	if dm != nil {
		envVars = dm.GenerateEnvVars(name, detection.Runtime, endpoints, proxyEnabled)
	}
	if portAllocs != nil {
		if alloc, ok := portAllocs.Services[name]; ok && alloc.IsHost() && alloc.Port > 0 {
			envVars["PORT"] = strconv.Itoa(alloc.Port)
		}
	}
	return envVars
}

// ComputedServiceEnv recomputes, from the config alone, the vars up injects
// into one service. Restart and the file watcher relaunch a single service
// long after up's own maps are gone; going through the same detection,
// allocation and endpoint steps keeps the relaunched process on the env it
// was started with. Nil when the service is unknown.
//
// Call it while the service is still running: a service without `port:`
// keeps the port it holds, which only its live process can tell.
func ComputedServiceEnv(
	ctx context.Context,
	dm interfaces.DiscoveryManager,
	lookup naming.ContainerLookup,
	deps *models.Deps,
	projectDir string,
	name string,
) map[string]string {
	detections, portAllocs := liveDetections(ctx, deps, projectDir)
	detection, ok := detections[name]
	if !ok {
		return nil
	}
	endpoints := buildEndpoints(ctx, lookup, deps, detections, portAllocs)
	return computedServiceEnv(dm, name, detection, endpoints, deps.Proxy, portAllocs)
}

// liveDetections repeats, from the config alone, the detection and port
// allocation `up` ran, keeping the ports running services already hold.
func liveDetections(
	ctx context.Context, deps *models.Deps, projectDir string,
) (DetectionMap, *PortAllocResult) {
	detections := BuildDetectionMap(deps)
	inferDepExpose(ctx, deps)
	portAllocs, err := AllocateHostPortsOwned(deps, detections, runningHostPorts(projectDir))
	if err != nil {
		// Discovery still works without the allocation; only PORT and the
		// published dep ports are lost.
		logging.WarnWithContext(ctx, "Port allocation failed while recomputing the running project",
			"error", err.Error())
		portAllocs = nil
	}
	if portAllocs != nil {
		reuseRunningDepHostPorts(ctx, deps, portAllocs)
	}
	applyPortAllocs(detections, portAllocs)
	return detections, portAllocs
}

// applyPortAllocs copies the allocator's picks onto the detections, which
// is where endpoints, proxy routes and the watcher read a port from.
func applyPortAllocs(detections DetectionMap, portAllocs *PortAllocResult) {
	if portAllocs == nil {
		return
	}
	for name, alloc := range portAllocs.Services {
		det := detections[name]
		det.Port = alloc.Port
		detections[name] = det
	}
	// For published deps, the container side of the first mapping: the proxy
	// reaches them by container name, where the host port does not exist.
	// buildEndpoints reads the host side from portAllocs.
	for name, alloc := range portAllocs.Deps {
		if len(alloc.Mappings) == 0 {
			continue
		}
		det := detections[name]
		det.Port = alloc.Mappings[0].ContainerPort
		detections[name] = det
	}
}
