package app

import (
	"context"
	"io"
	"os"
)

// RestartOptions contains options for the Restart use case
type RestartOptions struct {
	ConfigPath    string
	ProjectName   string
	All           bool
	IncludeInfra  bool
	ForceRecreate bool
	Services      []string
}

// RestartUseCase handles the "restart" use case
type RestartUseCase struct {
	deps *Dependencies
	Out  io.Writer
}

// NewRestartUseCase creates a new RestartUseCase
func NewRestartUseCase(deps *Dependencies) *RestartUseCase {
	return &RestartUseCase{deps: deps, Out: os.Stdout}
}

// Execute restarts services
func (uc *RestartUseCase) Execute(ctx context.Context, opts RestartOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}

	proj := ResolveYAMLProject(uc.deps, opts.ConfigPath)
	if proj == nil {
		return noProjectError(uc.deps, opts.ConfigPath)
	}
	// Restart mutates `.raioz.state.json` (new PIDs after re-launch).
	// Acquire the workspace lock so a concurrent `raioz up --watch`
	// save-state can't race.
	release, err := acquireRestartLock(ctx, uc.deps, proj.Deps.Project.Name)
	if err != nil {
		return err
	}
	defer release()
	return uc.RestartYAML(ctx, proj, opts)
}
