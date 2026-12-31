package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	raiozerrors "raioz/internal/errors"
	"raioz/internal/mocks"
	"raioz/internal/state"
)

// Pins the sentinel match. The substring → sentinel translation
// lives in internal/docker; app only knows the typed error.
func TestIsDockerUnreachable(t *testing.T) {
	wrapped := fmt.Errorf("docker ps: %w: exit status 1", interfaces.ErrDaemonUnreachable)

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"sentinel-wrapped", wrapped, true},
		{"sentinel direct", interfaces.ErrDaemonUnreachable, true},
		{"unrelated", errors.New("project label conflict"), false},
		{"raw CLI prose without sentinel", errors.New("Cannot connect to the Docker daemon"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDockerUnreachable(tt.err); got != tt.want {
				t.Errorf("isDockerUnreachable(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

// A daemon that does not answer must not look like a project with nothing to
// stop: plain `down` fails and forgets nothing, --force-state-cleanup clears
// what is on this side of Docker.
func TestDownWithDockerUnreachable(t *testing.T) {
	initI18nForTest(t)
	for _, force := range []bool{false, true} {
		t.Run(fmt.Sprintf("force=%v", force), func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			if err := state.SaveLocalState(dir, &models.LocalState{
				Project: "shop", HostPIDs: map[string]int{"web": 4242},
			}); err != nil {
				t.Fatal(err)
			}

			var killed []int
			prevKill := killProcessGroup
			killProcessGroup = func(pid int) { killed = append(killed, pid) }
			t.Cleanup(func() { killProcessGroup = prevKill })

			deps := newFullMockDeps()
			deps.ConfigLoader = &mocks.MockConfigLoader{
				LoadDepsFunc: func(string) (*models.Deps, []string, error) {
					return &models.Deps{Project: models.Project{Name: "shop"}}, nil, nil
				},
			}
			deps.DockerRunner = &mocks.MockDockerRunner{
				IsProjectActiveFunc: func(context.Context, string, string) (bool, error) {
					return false, fmt.Errorf("docker ps: %w", interfaces.ErrDaemonUnreachable)
				},
			}

			err := NewDownUseCase(deps).Execute(context.Background(), DownOptions{
				ConfigPath: filepath.Join(dir, "raioz.yaml"), ForceStateCleanup: force,
			})
			_, statErr := os.Stat(filepath.Join(dir, ".raioz.state.json"))

			if force {
				if err != nil || len(killed) != 1 || !os.IsNotExist(statErr) {
					t.Errorf("err=%v killed=%v state=%v, want nil, one PID and no state file", err, killed, statErr)
				}
				return
			}
			var rErr *raiozerrors.RaiozError
			if !errors.As(err, &rErr) || rErr.Code != raiozerrors.ErrCodeDockerNotRunning {
				t.Errorf("err = %v, want %s", err, raiozerrors.ErrCodeDockerNotRunning)
			}
			if len(killed) != 0 || statErr != nil {
				t.Errorf("killed=%v state=%v, want nothing touched", killed, statErr)
			}
		})
	}
}
