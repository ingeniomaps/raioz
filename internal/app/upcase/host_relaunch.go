package upcase

import (
	"context"

	"raioz/internal/domain/models"
	"raioz/internal/fingerprint"
	"raioz/internal/host"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/output"
	"raioz/internal/state"
)

// killOrphansFn is a package var so tests never scan real processes.
var killOrphansFn = host.KillOrphansByCwd

// keepsRunning reports whether the service is a host process that can stay
// as it is. One that runs with another configuration is stopped here, and
// the caller starts it like any service that is not up (ADR-052).
func (uc *UseCase) keepsRunning(ctx context.Context, p startServicesParams, name string) bool {
	pid := runningHostPID(p.portAllocs, name)
	if pid <= 0 {
		return false
	}
	detection := p.detections[name]
	svcCtx := uc.buildStartContext(name, p.deps.Services[name], detection, p)
	// A service that now runs in a container leaves its old process behind
	// whatever it was started with.
	if !detection.IsDocker() &&
		!fingerprint.Changed(recordedHostConfig(p.projectDir, name), svcCtx.ConfigFingerprint) {
		return true
	}
	output.PrintInfo(i18n.T("up.config_changed", name))
	stopHostProcessForRelaunch(ctx, p.deps, p.projectDir, name, pid)
	delete(p.portAllocs.RunningHost, name)
	return false
}

// stopHostProcessForRelaunch stops a host service with its whole process
// tree, daemons that detached from it included, and forgets its PID.
func stopHostProcessForRelaunch(
	ctx context.Context, deps *models.Deps, projectDir, name string, pid int,
) {
	svc := deps.Services[name]
	stopCommand := ""
	if svc.Commands != nil {
		stopCommand = svc.Commands.Down
	}
	path := anchored(projectDir, svc.Source.Path)
	if err := stopHostServiceFn(ctx, pid, stopCommand, path); err != nil {
		logging.WarnWithContext(ctx, "Could not stop the service before relaunching it",
			"service", name, "pid", pid, "error", err.Error())
	}
	killOrphansFn(path, host.ServiceMarker(deps.Project.Name, name))
	forgetHostPID(projectDir, name)
}

// recordedHostConfig returns the fingerprint a running host service was
// started with, "" when it is not known.
func recordedHostConfig(projectDir, name string) string {
	localState, err := state.LoadLocalState(projectDir)
	if err != nil || localState == nil {
		return ""
	}
	return localState.HostConfigs[name]
}

func forgetHostPID(projectDir, name string) {
	localState, err := state.LoadLocalState(projectDir)
	if err != nil || localState == nil {
		return
	}
	localState.DropHostPID(name)
	// Best-effort: a stale entry is caught by runningHostServices.
	_ = state.SaveLocalState(projectDir, localState)
}

// keepsDevOverride reports whether a dependency promoted with `raioz dev` to
// a host process is up with the configuration it has now; one that is up
// with another is stopped so the caller starts it again.
func keepsDevOverride(ctx context.Context, projectDir, name, localPath, wanted string) bool {
	if !devOverrideRunning(projectDir, name, localPath) {
		return false
	}
	if !fingerprint.Changed(recordedHostConfig(projectDir, name), wanted) {
		return true
	}
	output.PrintInfo(i18n.T("up.config_changed", name))
	localState, err := state.LoadLocalState(projectDir)
	if err != nil {
		return true
	}
	if err := stopHostServiceFn(ctx, localState.HostPIDs[name], "", localPath); err != nil {
		logging.WarnWithContext(ctx, "Could not stop the local dependency before relaunching it",
			"dependency", name, "error", err.Error())
	}
	forgetHostPID(projectDir, name)
	return false
}
