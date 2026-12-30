package upcase

import (
	"context"

	"raioz/internal/domain/models"
	"raioz/internal/host"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/output"
	"raioz/internal/state"
)

// portOwners maps each host port this run assigns to the entry that gets it.
func portOwners(deps *models.Deps, detections DetectionMap, result *PortAllocResult) map[int]string {
	owners := map[int]string{}
	for name, alloc := range result.Services {
		owners[alloc.Port] = name
	}
	for name, alloc := range result.Deps {
		for _, m := range alloc.Mappings {
			owners[m.HostPort] = name
		}
	}
	// The allocator only handles services that run on the host.
	for name, svc := range deps.Services {
		if det := detections[name]; det.IsDocker() && svc.Port > 0 {
			owners[svc.Port] = name
		}
	}
	delete(owners, 0)
	return owners
}

// givesUpPort reports whether an entry of this run holds a port that now
// belongs to another one. An entry outside the run is not moving anywhere.
func givesUpPort(deps *models.Deps, owners map[int]string, name string, held []int) bool {
	_, isService := deps.Services[name]
	_, isDep := deps.Infra[name]
	if !isService && !isDep {
		return false
	}
	for _, port := range held {
		if owner, taken := owners[port]; taken && owner != name {
			return true
		}
	}
	return false
}

// vacatePorts stops, before anything is started, whatever this project has
// running on a port that now belongs to another of its entries, so two of
// them can trade ports. Containers are only stopped: their runner replaces
// them later and carries their volumes over.
func vacatePorts(
	ctx context.Context, deps *models.Deps, detections DetectionMap, projectDir string, result *PortAllocResult,
) {
	owners := portOwners(deps, detections, result)
	if len(owners) == 0 {
		return
	}
	for name, pid := range result.RunningHost {
		held, _ := groupPortsFn(pid)
		if givesUpPort(deps, owners, name, held) {
			output.PrintInfo(i18n.T("up.config_changed", name))
			stopHostProcessForRelaunch(ctx, deps, projectDir, name, pid)
			delete(result.RunningHost, name)
		}
	}
	published, err := publishedPortsFn(ctx)
	if err != nil {
		logging.WarnWithContext(ctx, "Could not list the project's published ports", "error", err.Error())
		return
	}
	stopped := map[string]bool{}
	for _, c := range published {
		// A shared dependency has no project, and is not ours to stop.
		if c.Project == "" || c.Project != deps.Project.Name || stopped[c.Container] ||
			!givesUpPort(deps, owners, c.Service, []int{c.HostPort}) {
			continue
		}
		// Without a recorded configuration the runner would not replace it.
		if config, err := containerLabelFn(ctx, c.Container, naming.LabelConfig); err != nil || config == "" {
			continue
		}
		stopped[c.Container] = true
		output.PrintInfo(i18n.T("up.config_changed", c.Service))
		if err := stopContainerFn(ctx, c.Container); err != nil {
			logging.WarnWithContext(ctx, "Could not stop the container holding a port that moves",
				"container", c.Container, "error", err.Error())
		}
	}
}

// groupPortsFn is a package var so tests can stand in for /proc.
var groupPortsFn = host.GroupListeningPorts

// heldByMovingService reports whether the conflicting port is held by a host
// service of this project that this run places elsewhere. That is no
// conflict: vacatePorts stops it first.
func heldByMovingService(c PortBindConflict, projectDir string, result *PortAllocResult) bool {
	if projectDir == "" {
		return false
	}
	localState, err := state.LoadLocalState(projectDir)
	if err != nil || localState == nil {
		return false
	}
	for name, pid := range localState.HostPIDs {
		alloc, inRun := result.Services[name]
		if !inRun || name == c.Name || alloc.Port == c.Port || pid <= 0 || !isProcessAlive(pid) {
			continue
		}
		if held, known := host.ProcessGroupListensOn(pid, c.Port); known && held {
			return true
		}
	}
	return false
}

// servedHostPort returns the host port a dependency answers on. A shared one
// that another project keeps on its own configuration may not be on the port
// declared here, and a caller needs the one that works.
func servedHostPort(ctx context.Context, deps *models.Deps, name string, m DepPortMapping) int {
	entry, ok := deps.Infra[name]
	if !ok || entry.Inline == nil || !naming.IsSharedDep(entry.Inline.Name) {
		return m.HostPort
	}
	container := naming.DepContainer(deps.Project.Name, name, entry.Inline.Name)
	if live, err := publishedHostPortFn(ctx, container, m.ContainerPort); err == nil && live > 0 {
		return live
	}
	return m.HostPort
}
