package upcase

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"raioz/internal/domain/models"
	"raioz/internal/mocks"
)

func TestRefreshProxyRoute(t *testing.T) {
	initI18nUp(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM alpine\nEXPOSE 3002\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	image := func() map[string]models.InfraEntry {
		return map[string]models.InfraEntry{"postgres": {Inline: &models.Infra{Image: "postgres", Tag: "16"}}}
	}
	host := models.Service{Source: models.SourceConfig{Path: t.TempDir(), Command: "run"}}
	tests := []struct {
		name     string
		service  string
		proxy    bool
		hostPort int
		want     int // 0: the route is left alone
	}{
		{"dockerfile", "api", true, 0, 3002},
		{"host process", "hostapp", true, 4100, 4100},
		{"host process with no known port", "hostapp", true, 0, 0},
		{"dependency without HTTP", "postgres", true, 0, 0},
		{"proxy off", "api", false, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := 0
			pm := &mocks.MockProxyManager{RetargetRouteFunc: func(
				_ context.Context, _, service, _ string, port int,
			) error {
				if service != tt.service {
					t.Errorf("service = %q", service)
				}
				got = port
				return errors.New("reported, never fatal")
			}}
			deps := &models.Deps{
				Project: models.Project{Name: "shop"}, Proxy: tt.proxy, Infra: image(),
				Services: map[string]models.Service{
					"api": {Source: models.SourceConfig{Path: dir}}, "hostapp": host,
				},
			}
			RefreshProxyRoute(context.Background(), pm, nil, deps, t.TempDir(), tt.service, tt.hostPort)
			if got != tt.want {
				t.Errorf("port = %d, want %d", got, tt.want)
			}
		})
	}
}
