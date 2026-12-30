package upcase

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/output"
)

// preHookExec runs pre-hooks before starting services. A pre-hook failure
// aborts `raioz up` — use it for critical setup (secrets, env rendering).
func (uc *UseCase) preHookExec(ctx context.Context, deps *models.Deps, projectDir string) error {
	if len(deps.PreHook) == 0 {
		return nil
	}

	output.PrintProgress(i18n.T("up.running_pre_hook"))
	logging.InfoWithContext(ctx, "Executing pre-hook", "commands", deps.PreHook)

	if failed, err := runHookCommands(ctx, deps.PreHook, projectDir); err != nil {
		return errors.PreHookFailed(failed, err)
	}

	output.PrintProgressDone(i18n.T("up.pre_hook_done"))
	return nil
}

// preUpHookExec runs `preUp:` between infra/sibling-spawn and
// service start. Failure aborts the up (ADR-024).
func (uc *UseCase) preUpHookExec(ctx context.Context, deps *models.Deps, projectDir string) error {
	if len(deps.PreUpHook) == 0 {
		return nil
	}

	output.PrintProgress(i18n.T("up.running_pre_up_hook"))
	logging.InfoWithContext(ctx, "Executing pre-up hook", "commands", deps.PreUpHook)

	if failed, err := runHookCommands(ctx, deps.PreUpHook, projectDir); err != nil {
		return errors.PreUpHookFailed(failed, err)
	}

	output.PrintProgressDone(i18n.T("up.pre_up_hook_done"))
	return nil
}

// postHookExec runs post-hooks after starting services. Post-hook failures
// are logged as warnings and do NOT fail `raioz up` — services are already
// running and the user can inspect the warning.
func (uc *UseCase) postHookExec(ctx context.Context, deps *models.Deps, projectDir string) {
	if len(deps.PostHook) == 0 {
		return
	}

	output.PrintProgress(i18n.T("up.running_post_hook"))
	logging.InfoWithContext(ctx, "Executing post-hook", "commands", deps.PostHook)

	if failed, err := runHookCommands(ctx, deps.PostHook, projectDir); err != nil {
		logging.WarnWithContext(ctx, "Post-hook failed", "command", failed, "error", err.Error())
		output.PrintWarning(fmt.Sprintf(i18n.T("up.post_hook_failed"), failed))
		return
	}

	output.PrintProgressDone(i18n.T("up.post_hook_done"))
}

// runHookCommands runs each entry in a shell of its own, stopping at the
// first failure. It returns the entry that failed, and an error carrying
// its output.
func runHookCommands(ctx context.Context, commands models.HookCommands, dir string) (string, error) {
	for _, command := range commands {
		command = strings.TrimSpace(command)
		if command == "" {
			continue
		}
		cmd := exec.CommandContext(ctx, "sh", "-c", command)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return command, fmt.Errorf("%w\n%s", err, string(out))
		}
	}
	return "", nil
}
