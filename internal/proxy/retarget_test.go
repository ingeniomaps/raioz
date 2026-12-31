package proxy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/naming"
)

// A later process moves one route: the others, and the hostname the route
// is served under, stay as `up` wrote them.
func TestRetargetRoute(t *testing.T) {
	for _, workspace := range []string{"", "acme"} {
		t.Run("workspace="+workspace, func(t *testing.T) {
			withHome(t)
			naming.SetPrefix(workspace)
			t.Cleanup(func() { naming.SetPrefix("") })
			calls := filepath.Join(t.TempDir(), "calls")
			withFakeRuntime(t, writeFakeBinary(t, t.TempDir(), "docker",
				"#!/bin/sh\necho \"$*\" >> "+calls+"\n[ \"$1\" = inspect ] && echo running\nexit 0\n"))

			cfg := interfaces.ProxyConfig{ProjectName: "shop", Workspace: workspace, Domain: "acme.test"}
			up := NewManager("/certs")
			up.Configure(cfg)
			up.networkName = "net"
			for _, r := range []interfaces.ProxyRoute{
				{ServiceName: "api", Hostname: "backend", Target: "c-api", Port: 3001},
				{ServiceName: "web", Hostname: "web", Target: "c-web", Port: 3000},
			} {
				_ = up.AddRoute(context.Background(), r)
			}
			if err := up.SaveProjectRoutes(); err != nil {
				t.Fatal(err)
			}
			caddyfile, err := up.generateCaddyfile()
			if err != nil {
				t.Fatal(err)
			}

			retarget := func(service string, port int) string {
				t.Helper()
				_ = os.Remove(calls)
				later := NewManager("/certs")
				later.Configure(cfg)
				if err := later.RetargetRoute(context.Background(), "net", service, "c-"+service, port); err != nil {
					t.Fatal(err)
				}
				out, _ := os.ReadFile(calls)
				return string(out)
			}

			next := NewManager("/certs")
			next.Configure(cfg)
			if got := next.PersistedRoutes("net"); len(got) != 2 {
				t.Errorf("a later run reads %d routes, want 2", len(got))
			}

			if got := retarget("api", 3001); strings.Contains(got, "reload") {
				t.Error("an unchanged route must not reload the proxy")
			}
			if got := retarget("ghost", 1); strings.Contains(got, "reload") {
				t.Error("a service without a route must not get one")
			}
			if got := retarget("api", 3002); !strings.Contains(got, "caddy reload") {
				t.Errorf("proxy not reloaded: %q", got)
			}
			body, _ := os.ReadFile(caddyfile)
			for _, want := range []string{"backend.acme.test", "c-api:3002", "web.acme.test", "c-web:3000"} {
				if !strings.Contains(string(body), want) {
					t.Errorf("Caddyfile lacks %q:\n%s", want, body)
				}
			}
			if strings.Contains(string(body), "3001") {
				t.Error("the old upstream is still routed")
			}
		})
	}
}

func TestRetargetRoute_NoRoutesFile(t *testing.T) {
	withHome(t)
	m := NewManager("")
	m.Configure(interfaces.ProxyConfig{ProjectName: "shop"})
	if err := m.RetargetRoute(context.Background(), "net", "api", "c", 1); err != nil {
		t.Errorf("a project without a proxy has nothing to update: %v", err)
	}
}
