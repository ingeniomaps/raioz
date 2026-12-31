package app

import (
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/mocks"
)

// Every command that needs the project's config reports why it has none. They
// used to fall back to a liveness probe that answered "not running" for a
// project whose containers were up behind a config that no longer parsed.
func TestCommandsReportAConfigThatDoesNotLoad(t *testing.T) {
	initI18nForTest(t)
	commands := map[string]func(*Dependencies, string) error{
		"down": func(d *Dependencies, cfg string) error {
			return NewDownUseCase(d).Execute(context.Background(), DownOptions{ConfigPath: cfg, ProjectName: "shop"})
		},
		"logs": func(d *Dependencies, cfg string) error {
			return NewLogsUseCase(d).Execute(context.Background(), LogsOptions{ConfigPath: cfg, ProjectName: "shop"})
		},
		"exec": func(d *Dependencies, cfg string) error {
			return NewExecUseCase(d).Execute(context.Background(),
				ExecOptions{ConfigPath: cfg, ProjectName: "shop", Service: "api"})
		},
		"restart": func(d *Dependencies, cfg string) error {
			return NewRestartUseCase(d).Execute(context.Background(),
				RestartOptions{ConfigPath: cfg, ProjectName: "shop", All: true})
		},
		"check": func(d *Dependencies, cfg string) error {
			_, err := NewCheckUseCase(d).Execute(context.Background(), CheckOptions{ConfigPath: cfg, ProjectName: "shop"})
			return err
		},
	}

	for name, run := range commands {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			deps := newFullMockDeps()
			deps.ConfigLoader = &mocks.MockConfigLoader{
				LoadDepsFunc: func(string) (*models.Deps, []string, error) {
					return nil, nil, fmt.Errorf("line 7: bad indentation")
				},
			}
			deps.DockerRunner = &mocks.MockDockerRunner{
				IsProjectActiveFunc: func(context.Context, string, string) (bool, error) {
					t.Error("a config that does not load must not be answered from Docker")
					return false, nil
				},
			}

			broken := filepath.Join(t.TempDir(), "raioz.yaml")
			if err := os.WriteFile(broken, []byte("project: ["), 0o600); err != nil {
				t.Fatal(err)
			}
			err := run(deps, broken)
			var rErr *errors.RaiozError
			if !stderrors.As(err, &rErr) || rErr.Code != errors.ErrCodeInvalidConfig {
				t.Fatalf("err = %v, want %s", err, errors.ErrCodeInvalidConfig)
			}
			if !strings.Contains(err.Error(), broken) || !strings.Contains(err.Error(), "line 7") {
				t.Errorf("error must name the file and the cause, got: %v", err)
			}

			if err := run(deps, ""); !stderrors.As(err, &rErr) || rErr.Code != errors.ErrCodeInvalidConfig {
				t.Errorf("with no config at all: err = %v, want %s", err, errors.ErrCodeInvalidConfig)
			}
		})
	}
}
