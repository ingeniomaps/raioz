package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	raiozErrors "raioz/internal/errors"
	"raioz/internal/host"
	"raioz/internal/mocks"
	"raioz/internal/workspace"
)

// testDownMocks holds all mocks used by DownUseCase tests.
type testDownMocks struct {
	configLoader *mocks.MockConfigLoader
	validator    *mocks.MockValidator
	dockerRunner *mocks.MockDockerRunner
	gitRepo      *mocks.MockGitRepository
	wsMgr        *mocks.MockWorkspaceManager
	stateMgr     *mocks.MockStateManager
	lockMgr      *mocks.MockLockManager
	hostRunner   *mocks.MockHostRunner
	envMgr       *mocks.MockEnvManager
}

// newTestDownDeps creates a Dependencies with all mocks pre-configured for the
// happy-path full-down scenario. Each test overrides what it needs.
func newTestDownDeps(tmpDir string) (*Dependencies, *testDownMocks) {
	ws := &workspace.Workspace{
		Root:        tmpDir,
		ServicesDir: filepath.Join(tmpDir, "services"),
		EnvDir:      filepath.Join(tmpDir, "env"),
	}

	statePath := filepath.Join(tmpDir, "state.json")
	composePath := filepath.Join(tmpDir, "docker-compose.yml")

	defaultDeps := &models.Deps{
		Project: models.Project{Name: "test-project"},
		Network: models.NetworkConfig{Name: "test-network"},
		Services: map[string]models.Service{
			"api": {Source: models.SourceConfig{Kind: "docker"}},
		},
	}

	m := &testDownMocks{
		configLoader: &mocks.MockConfigLoader{
			LoadDepsFunc: func(configPath string) (*models.Deps, []string, error) {
				return defaultDeps, nil, nil
			},
		},
		validator: &mocks.MockValidator{},
		dockerRunner: &mocks.MockDockerRunner{
			// ADR-011 Phase 2: down now uses IsProjectActive for liveness.
			IsProjectActiveFunc: func(ctx context.Context, w, p string) (bool, error) {
				return true, nil
			},
			DownWithContextFunc: func(ctx context.Context, cp string) error {
				return nil
			},
			IsNetworkInUseWithContextFunc: func(ctx context.Context, name string) (bool, error) {
				return false, nil
			},
			GetNetworkProjectsFunc: func(name string, baseDir string) ([]string, error) {
				return nil, nil
			},
			ExtractNamedVolumesFunc: func(volumes []string) ([]string, error) {
				return nil, nil
			},
			CleanUnusedImagesWithContextFunc: func(ctx context.Context, dryRun bool) ([]string, error) {
				return nil, nil
			},
			CleanUnusedVolumesWithContextFunc: func(ctx context.Context, dryRun bool, force bool) ([]string, error) {
				return nil, nil
			},
		},
		gitRepo: &mocks.MockGitRepository{},
		wsMgr: &mocks.MockWorkspaceManager{
			ResolveFunc: func(projectName string) (*workspace.Workspace, error) {
				return ws, nil
			},
			GetRootFunc: func(w *workspace.Workspace) string {
				return w.Root
			},
			GetComposePathFunc: func(w *workspace.Workspace) string {
				return composePath
			},
			GetStatePathFunc: func(w *workspace.Workspace) string {
				return statePath
			},
			GetBaseDirFromWorkspaceFunc: func(w *workspace.Workspace) string {
				return tmpDir
			},
		},
		stateMgr: &mocks.MockStateManager{
			ExistsFunc: func(w *workspace.Workspace) bool {
				return true
			},
			LoadFunc: func(w *workspace.Workspace) (*models.Deps, error) {
				return defaultDeps, nil
			},
			RemoveProjectFunc: func(projectName string) error {
				return nil
			},
		},
		lockMgr: &mocks.MockLockManager{
			AcquireFunc: func(w *workspace.Workspace) (interfaces.Lock, error) {
				return &mocks.MockLock{}, nil
			},
		},
		hostRunner: &mocks.MockHostRunner{
			LoadProcessesStateFunc: func(w *workspace.Workspace) (map[string]*host.ProcessInfo, error) {
				return nil, nil
			},
			RemoveProcessesStateFunc: func(w *workspace.Workspace) error {
				return nil
			},
		},
		envMgr: &mocks.MockEnvManager{},
	}

	deps := NewDependenciesWithMocks(
		m.configLoader,
		m.validator,
		m.dockerRunner,
		m.gitRepo,
		m.wsMgr,
		m.stateMgr,
		m.lockMgr,
		m.hostRunner,
		m.envMgr,
		nil, // ProxyManager — not exercised by this test
		nil, // DiscoveryManager
		nil, // SnapshotManager
		nil, // TunnelManager
	)

	return deps, m
}

func TestDownUseCase_Execute_ProjectNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	deps, m := newTestDownDeps(tmpDir)

	// ConfigLoader returns nil deps, and no project name provided
	m.configLoader.LoadDepsFunc = func(configPath string) (*models.Deps, []string, error) {
		return nil, nil, nil
	}

	uc := NewDownUseCase(deps)
	err := uc.Execute(context.Background(), DownOptions{})

	if err == nil {
		t.Fatal("expected error when project cannot be determined, got nil")
	}

	var rErr *raiozErrors.RaiozError
	if !errors.As(err, &rErr) {
		t.Fatalf("expected RaiozError, got %T: %v", err, err)
	}
	if rErr.Code != raiozErrors.ErrCodeInvalidConfig {
		t.Errorf("expected error code %s, got %s", raiozErrors.ErrCodeInvalidConfig, rErr.Code)
	}
}
