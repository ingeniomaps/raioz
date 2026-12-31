package app

import (
	"context"
)

// ExecOptions contains options for the Exec use case
type ExecOptions struct {
	ConfigPath  string
	ProjectName string
	Service     string
	Command     []string
	Interactive bool
}

// ExecUseCase handles the "exec" use case
type ExecUseCase struct {
	deps *Dependencies
}

// NewExecUseCase creates a new ExecUseCase
func NewExecUseCase(deps *Dependencies) *ExecUseCase {
	return &ExecUseCase{deps: deps}
}

// Execute runs a command inside a running container
func (uc *ExecUseCase) Execute(ctx context.Context, opts ExecOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}

	proj := ResolveYAMLProject(uc.deps, opts.ConfigPath)
	if proj == nil {
		return noProjectError(uc.deps, opts.ConfigPath)
	}
	return ExecYAML(ctx, proj, opts.Service, opts.Command, opts.Interactive)
}
