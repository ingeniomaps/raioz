package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"raioz/internal/domain/models"
	"raioz/internal/state"
)

func TestHealthUseCase_LeftOutServices(t *testing.T) {
	const web = "web"
	const worker = "worker"
	cases := []struct {
		name      string
		requested []string
		endpoint  string
		container ContainerState
		found     bool
		wantErr   bool
	}{
		{"left out and stopped", []string{web}, "", ContainerState{}, false, false},
		{"left out with a silent endpoint", []string{web}, "/h", ContainerState{}, false, false},
		{"left out but its container is broken", []string{web}, "/h", ContainerState{Status: "running"}, true, true},
		{"asked for and stopped", []string{web, worker}, "", ContainerState{}, false, true},
		{"state from an older version", nil, "", ContainerState{}, false, true},
		{"nothing asked for", []string{}, "", ContainerState{}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			initI18nForTest(t)
			stubContainerProbe(t, tc.container, tc.found)
			prev := healthEndpointProbe
			healthEndpointProbe = func(_ context.Context, url string) bool { return strings.Contains(url, ":3000/") }
			t.Cleanup(func() { healthEndpointProbe = prev })

			proj := healthProject(t, map[string]models.Service{
				web: {Port: 3000, HealthEndpoint: "/h"},
				worker: {
					Port: 3001, HealthEndpoint: tc.endpoint,
					ProxyOverride: &models.ServiceProxyOverride{Target: "test-worker"},
				},
			}, nil)
			if err := state.SaveLocalState(filepath.Dir(proj.ConfigPath), &models.LocalState{
				Project: "test", LastUp: time.Now(), Requested: tc.requested,
			}); err != nil {
				t.Fatal(err)
			}

			var err error
			out := captureStdout(t, func() {
				err = NewHealthUseCase(&Dependencies{}).reportHealth(context.Background(), proj)
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v\n%s", err, tc.wantErr, out)
			}
			if !strings.Contains(out, worker) {
				t.Errorf("a left-out service must still be listed:\n%s", out)
			}
			if !tc.wantErr && !strings.Contains(out, "(1)") {
				t.Errorf("a left-out service must not be counted:\n%s", out)
			}
		})
	}
}
