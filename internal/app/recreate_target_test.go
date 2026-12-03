package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/mocks"
	"raioz/internal/naming"
)

// A container still running after the stop must fail the recreate instead
// of letting Start reuse it and report the old config as recreated.
func TestRecreateTarget_StillRunningAfterStop(t *testing.T) {
	svc := interfaces.ServiceContext{
		Name:          "kv",
		ProjectName:   "recreate-" + strings.ToLower(t.Name()),
		ContainerName: "recreate-kv",
		EnvVars:       map[string]string{"RAIOZ_IMAGE": "redis:7"},
		Detection:     models.DetectResult{Runtime: models.RuntimeImage},
	}
	// Put the generated compose on disk so the stop goes through the mock.
	compose := filepath.Join(filepath.Dir(naming.DepComposePath(svc.ProjectName, svc.Name)), "docker-compose.yml")
	if err := os.MkdirAll(filepath.Dir(compose), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(compose, []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(naming.TempDir(svc.ProjectName)) })

	for _, tc := range []struct {
		state   string
		wantErr bool
	}{
		{state: "running", wantErr: true},
		{state: "", wantErr: false},
	} {
		t.Run("state="+tc.state, func(t *testing.T) {
			started := false
			runner := &mocks.MockDockerRunner{
				DownWithContextFunc: func(context.Context, string) error { return nil },
				GetContainerStatusByNameFunc: func(context.Context, string) (string, error) {
					return tc.state, nil
				},
				UpWithContextFunc: func(context.Context, string) error {
					started = true
					return nil
				},
			}
			// A fresh context per build: generateCompose consumes RAIOZ_IMAGE.
			build := func() (interfaces.ServiceContext, bool) {
				s := svc
				s.EnvVars = map[string]string{"RAIOZ_IMAGE": "redis:7"}
				return s, true
			}

			err := recreateTarget(context.Background(), runner, build)
			if (err != nil) != tc.wantErr {
				t.Fatalf("recreateTarget error = %v, wantErr %v", err, tc.wantErr)
			}
			if started == tc.wantErr {
				t.Errorf("start called = %v, want %v", started, !tc.wantErr)
			}
		})
	}
}
