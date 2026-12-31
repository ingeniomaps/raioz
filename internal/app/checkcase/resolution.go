package checkcase

import (
	"os"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/i18n"
)

// resolveWorkspace resolves the workspace and determines the project
// and workspace names. The workspace name is needed by ADR-011 Phase 2
// liveness probes (docker.IsProjectActive needs both).
func (uc *UseCase) resolveWorkspace(opts Options) (string, string, *interfaces.Workspace, error) {
	projectName := opts.ProjectName
	var workspaceName string
	if projectName == "" {
		deps, _, loadErr := uc.deps.ConfigLoader.LoadDeps(opts.ConfigPath)
		if deps != nil {
			projectName = deps.Project.Name
			workspaceName = deps.GetWorkspaceName()
		} else {
			// A config that is there and does not load: say why.
			configFile := opts.ConfigPath
			if configFile == "" {
				// The error above came from loading "nothing"; ask the
				// file that is actually there.
				configFile = "raioz.yaml"
				if _, statErr := os.Stat(configFile); statErr != nil {
					// Only the legacy file is here: let its own error
					// ("no longer supported, run migrate yaml") speak.
					configFile = ".raioz.json"
				}
				_, _, loadErr = uc.deps.ConfigLoader.LoadDeps(configFile)
			}
			if _, statErr := os.Stat(configFile); statErr == nil && loadErr != nil {
				return "", "", nil, errors.New(
					errors.ErrCodeInvalidConfig,
					i18n.T("error.config_invalid", configFile, loadErr.Error()),
				).WithSuggestion(errors.SuggestionOr(loadErr, i18n.T("error.config_invalid_suggestion")))
			}
			return "", "", nil, errors.New(
				errors.ErrCodeInvalidConfig,
				i18n.T("error.check_could_not_determine_project"),
			).WithSuggestion(
				i18n.T("error.check_could_not_determine_project_suggestion"),
			)
		}
	} else {
		deps, _, _ := uc.deps.ConfigLoader.LoadDeps(opts.ConfigPath)
		if deps != nil && deps.Project.Name == projectName {
			workspaceName = deps.GetWorkspaceName()
		} else {
			workspaceName = projectName
		}
	}

	ws, err := uc.deps.Workspace.Resolve(workspaceName)
	if err != nil {
		return "", "", nil, errors.New(
			errors.ErrCodeWorkspaceError,
			i18n.T("error.check_workspace_resolve"),
		).WithSuggestion(
			i18n.T("error.check_workspace_resolve_suggestion"),
		).WithContext("project", projectName).WithError(err)
	}

	return projectName, workspaceName, ws, nil
}

// loadConfig loads the current configuration
func (uc *UseCase) loadConfig(configPath string) (*models.Deps, error) {
	currentDeps, _, err := uc.deps.ConfigLoader.LoadDeps(configPath)
	if err != nil {
		return nil, errors.New(
			errors.ErrCodeInvalidConfig,
			i18n.T("error.check_load_config"),
		).WithSuggestion(
			i18n.T("error.check_load_config_suggestion"),
		).WithError(err)
	}
	return currentDeps, nil
}
