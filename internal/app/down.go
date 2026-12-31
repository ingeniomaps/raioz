package app

import (
	"context"
	"os"

	"raioz/internal/logging"
	"raioz/internal/output"
)

// DownOptions contains options for the Down use case
type DownOptions struct {
	ProjectName string
	ConfigPath  string
	All         bool
	PruneShared bool
	// Conflicting stops other active raioz projects (cross-workspace)
	// whose published host ports collide with the cwd's raioz.yaml.
	// Mutually exclusive with the regular per-cwd down — when set, the
	// cwd project itself is NOT touched.
	Conflicting bool
	// AllProjects stops every active raioz project except the cwd's.
	// Same exclusivity rule as Conflicting.
	AllProjects bool
	// Yes approves up front the stopping of projects other than the cwd
	// one (All, Conflicting, AllProjects). Without it the command lists
	// them and asks.
	Yes bool
	// Services restricts the down to a subset of services / dependencies
	// declared in raioz.yaml. Empty means "whole state" (legacy
	// behavior). When non-empty, only these are stopped — network, proxy
	// and state file are left intact so the rest of the project keeps
	// running.
	Services []string
	// ForceStateCleanup runs host-process + state-file cleanup when
	// Docker is unreachable. Surviving containers are surfaced by
	// label in the warning so the user can `docker rm` them later.
	ForceStateCleanup bool
}

// DownUseCase handles the "down" use case - stopping a project
type DownUseCase struct {
	deps *Dependencies
}

// NewDownUseCase creates a new DownUseCase with injected dependencies
func NewDownUseCase(deps *Dependencies) *DownUseCase {
	return &DownUseCase{
		deps: deps,
	}
}

// Execute executes the down use case
func (uc *DownUseCase) Execute(ctx context.Context, opts DownOptions) error {
	ctx = logging.WithRequestID(ctx)
	ctx = logging.WithOperation(ctx, "raioz down")

	// `--conflicting` / `--all-projects` are short-circuits: they tear
	// down OTHER projects' containers (cross-workspace) and never touch
	// the cwd's project. Skip every other branch.
	if opts.Conflicting || opts.AllProjects {
		return uc.downOtherProjectsOnly(ctx, opts)
	}

	// What the loader has to say about the config comes first: printed
	// after the teardown it reads as something `down` just caused.
	configPath := opts.ConfigPath
	if configPath == "" {
		configPath = resolveDownConfigPath()
	}
	deps, warnings, loadErr := uc.deps.ConfigLoader.LoadDeps(configPath)
	for _, w := range warnings {
		output.PrintWarning(w)
	}
	if loadErr != nil || deps == nil {
		return noProjectError(uc.deps, opts.ConfigPath)
	}

	ctx = logging.WithProject(ctx, deps.Project.Name)

	if len(opts.Services) == 0 {
		if handled, err := uc.downWithoutDocker(ctx, opts, deps, configPath); handled {
			return err
		}
	}
	return uc.downOrchestrated(ctx, opts)
}

// resolveDownConfigPath finds the config file in the current directory.
func resolveDownConfigPath() string {
	candidates := []string{"raioz.yaml", "raioz.yml", ".raioz.json"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}
