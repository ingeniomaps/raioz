package app

import (
	"context"
	"errors"
	"path/filepath"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	raiozerrors "raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/output"
	"raioz/internal/root"
	"raioz/internal/state"
)

// isDockerUnreachable reads the typed sentinel
// interfaces.ErrDaemonUnreachable that the docker adapter wraps onto
// daemon-down failures. The CLI prose → sentinel translation lives in
// internal/docker; the app layer no longer matches strings.
func isDockerUnreachable(err error) bool {
	return errors.Is(err, interfaces.ErrDaemonUnreachable)
}

// downWithoutDocker handles a `down` whose Docker daemon does not answer. The
// normal path would find no container to stop, report success and forget a
// project that comes back with the daemon. handled is false when it answers.
func (uc *DownUseCase) downWithoutDocker(
	ctx context.Context, opts DownOptions, deps *models.Deps, configPath string,
) (handled bool, err error) {
	_, probeErr := uc.deps.DockerRunner.IsProjectActive(ctx, "", deps.Project.Name)
	if !isDockerUnreachable(probeErr) {
		return false, nil
	}
	if !opts.ForceStateCleanup {
		return true, raiozerrors.New(
			raiozerrors.ErrCodeDockerNotRunning, i18n.T("error.docker_unreachable"),
		).WithSuggestion(i18n.T("error.docker_unreachable_suggestion")).
			WithContext("project", deps.Project.Name).WithError(probeErr)
	}
	uc.forceOfflineCleanup(ctx, deps, configPath, probeErr)
	return true, nil
}

// forceOfflineCleanup runs the cleanup steps that don't touch Docker: host
// processes, LocalState and raioz.root.json (ADR-023). The warning names the
// label so surviving containers can be removed once the daemon is back.
func (uc *DownUseCase) forceOfflineCleanup(
	ctx context.Context, deps *models.Deps, configPath string, probeErr error,
) {
	project := deps.Project.Name
	output.PrintWarning(i18n.T("warning.docker_unreachable_force_cleanup", project))
	logging.WarnWithContext(ctx, "Docker unreachable; proceeding with offline state cleanup",
		"project", project, "error", probeErr.Error())

	projectDir, _ := filepath.Abs(filepath.Dir(configPath))
	runCustomStopCommands(ctx, deps, projectDir)
	if local, _ := state.LoadLocalState(projectDir); local != nil {
		for name, pid := range local.HostPIDs {
			if pid > 0 {
				killProcessGroup(pid)
				sweepLauncherOrphans(ctx, deps, projectDir, name)
			}
		}
	}
	if err := state.RemoveLocalState(projectDir); err != nil {
		logging.WarnWithContext(ctx, "Failed to remove local state",
			"project", project, "error", err.Error())
	}

	if ws, err := uc.deps.Workspace.Resolve(deps.GetWorkspaceName()); err == nil && ws != nil {
		if err := root.Delete(ws); err != nil {
			logging.WarnWithContext(ctx, "Failed to remove raioz.root.json",
				"project", project, "error", err.Error())
		}
	}

	output.PrintSuccess(i18n.T("output.offline_cleanup_done", project))
}
