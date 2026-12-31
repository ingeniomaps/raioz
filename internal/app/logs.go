package app

import (
	"context"
)

// LogsOptions contains options for the Logs use case
type LogsOptions struct {
	ConfigPath  string
	ProjectName string
	Follow      bool
	Tail        int
	All         bool
	Services    []string
}

// LogsUseCase handles the "logs" use case
type LogsUseCase struct {
	deps *Dependencies
}

// NewLogsUseCase creates a new LogsUseCase with injected dependencies
func NewLogsUseCase(deps *Dependencies) *LogsUseCase {
	return &LogsUseCase{deps: deps}
}

// Execute executes the logs use case
func (uc *LogsUseCase) Execute(ctx context.Context, opts LogsOptions) error {
	proj := ResolveYAMLProject(uc.deps, opts.ConfigPath)
	if proj == nil {
		return noProjectError(uc.deps, opts.ConfigPath)
	}
	return LogsYAML(ctx, proj, opts.Services, opts.Follow, opts.Tail)
}
