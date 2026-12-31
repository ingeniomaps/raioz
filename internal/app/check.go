package app

import "context"

// CheckOptions contains options for the Check use case
type CheckOptions struct {
	ProjectName string
	ConfigPath  string
}

// CheckResult says whether the configuration has problems. CheckYAML has
// already printed them.
type CheckResult struct {
	HasIssues bool
}

// CheckUseCase handles the "check" use case
type CheckUseCase struct {
	deps *Dependencies
}

// NewCheckUseCase creates a new CheckUseCase with injected dependencies
func NewCheckUseCase(deps *Dependencies) *CheckUseCase {
	return &CheckUseCase{deps: deps}
}

// Execute validates the project's configuration without starting anything.
func (uc *CheckUseCase) Execute(_ context.Context, opts CheckOptions) (*CheckResult, error) {
	proj := ResolveYAMLProject(uc.deps, opts.ConfigPath)
	if proj == nil {
		return nil, noProjectError(uc.deps, opts.ConfigPath)
	}
	return &CheckResult{HasIssues: CheckYAML(proj) != nil}, nil
}
