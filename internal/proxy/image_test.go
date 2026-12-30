package proxy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/naming"
)

const pinnedImage = "caddy:2.11.8-alpine"

// imageBench persists a sibling "shop" that declares siblingImage and returns
// a manager for "blog" that declares image, over a fake docker whose proxy
// runs `running` ("" = no proxy). calls reads what docker was asked.
func imageBench(t *testing.T, siblingImage, image, running, pull string) (m *Manager, calls func() string) {
	t.Helper()
	withHome(t)
	withFreePortsForProxy(t)
	naming.SetPrefix("acme")
	t.Cleanup(func() { naming.SetPrefix("") })
	log := filepath.Join(t.TempDir(), "calls")
	state := "echo running"
	if running == "" {
		state = "exit 1"
	}
	withFakeRuntime(t, writeFakeBinary(t, t.TempDir(), "docker", `#!/bin/sh
echo "$*" >> `+log+`
case "$1 $3" in
  "image "*) exit 1 ;;
  "pull "*) `+pull+` ;;
  "inspect "*State*) `+state+` ;;
  "inspect "*Config.Image*) echo `+running+` ;;
  "inspect "*HostConfig*)
    echo '{"PortBindings":{},"Memory":134217728,"NanoCpus":500000000}'
    echo '{"net":{"IPAMConfig":{"IPv4Address":"10.9.1.1"}}}' ;;
esac
exit 0
`))
	base := interfaces.ProxyConfig{Workspace: "acme", TLSMode: interfaces.TLSModeACME, Domain: "acme.test"}

	shop := base
	shop.ProjectName, shop.Image, shop.Domain = "shop", siblingImage, "shop.test"
	sibling := NewManager("")
	sibling.Configure(shop)
	_ = sibling.AddRoute(context.Background(), interfaces.ProxyRoute{ServiceName: "web", Hostname: "web", Target: "w", Port: 1})
	if err := sibling.SaveProjectRoutes(); err != nil {
		t.Fatal(err)
	}

	blog := base
	blog.ProjectName, blog.Image = "blog", image
	m = NewManager("")
	m.Configure(blog)
	_ = m.AddRoute(context.Background(), interfaces.ProxyRoute{ServiceName: "api", Hostname: "api", Target: "a", Port: 1})
	return m, func() string {
		out, _ := os.ReadFile(log)
		return string(out)
	}
}

func TestStart_Image(t *testing.T) {
	tests := []struct {
		name, sibling, own, running string
		want                        string // "" = the proxy is left in place
	}{
		{"default", "", "", "", models.DefaultProxyImage},
		{"declared", "", pinnedImage, "", pinnedImage},
		{"inherits the sibling's", pinnedImage, "", "", pinnedImage},
		{"running the right one", "", pinnedImage, pinnedImage, ""},
		{"running the right one, long name", "", pinnedImage, "docker.io/library/" + pinnedImage, ""},
		{"running another", "", pinnedImage, "caddy:latest", pinnedImage},
		{"running an older default", "", "", "caddy:latest", models.DefaultProxyImage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, calls := imageBench(t, tt.sibling, tt.own, tt.running, "exit 0")
			stubProxyAnswers(t)
			if err := m.Start(context.Background(), "net"); err != nil {
				t.Fatal(err)
			}
			run := ""
			for line := range strings.SplitSeq(calls(), "\n") {
				if strings.HasPrefix(line, "run ") {
					run = line
				}
			}
			if tt.want == "" {
				if run != "" || !strings.Contains(calls(), "caddy reload") {
					t.Errorf("proxy was not just reloaded:\n%s", calls())
				}
				return
			}
			if !strings.HasSuffix(run, " "+tt.want) {
				t.Errorf("run = %q, want image %s", run, tt.want)
			}
		})
	}
}

// Replacing the shared proxy must not change how the sibling reaches it.
func TestStart_RecreateKeepsWhatSiblingsUse(t *testing.T) {
	m, calls := imageBench(t, "", pinnedImage, "caddy:latest", "exit 0")
	stubProxyAnswers(t)
	if err := m.Start(context.Background(), "net"); err != nil {
		t.Fatal(err)
	}
	got := calls()
	for _, want := range []string{
		"--ip 10.9.1.1", "--memory 134217728", "--cpus 0.5",
		"--network-alias web.shop.test", "--network-alias api.acme.test",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("new proxy lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "-p ") {
		t.Errorf("an unpublished proxy became published:\n%s", got)
	}
}

func TestStart_FailedPullLeavesProxyServing(t *testing.T) {
	m, calls := imageBench(t, "", pinnedImage, "caddy:latest", "exit 1")
	if err := m.SaveProjectRoutes(); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(context.Background(), "net"); err == nil {
		t.Fatal("a failed pull must be reported")
	}
	if strings.Contains(calls(), "rm -f") {
		t.Errorf("the running proxy was removed:\n%s", calls())
	}
	for _, pp := range m.loadAllProjectRoutes() {
		if pp.Image != "" {
			t.Errorf("%s still records %s for siblings to inherit", pp.Project, pp.Image)
		}
	}
}

func TestImageConflict(t *testing.T) {
	tests := []struct {
		name, sibling, own, running string
		want                        string
	}{
		{"different", "caddy:2.11.9-alpine", pinnedImage, "caddy:2.11.9-alpine", "shop"},
		{"same", pinnedImage, pinnedImage, pinnedImage, ""},
		{"only the sibling declares", pinnedImage, "", pinnedImage, ""},
		{"only this one declares", "", pinnedImage, "caddy:latest", ""},
		{"no proxy running", "caddy:2.11.9-alpine", pinnedImage, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := imageBench(t, tt.sibling, tt.own, tt.running, "exit 0")
			if got, _ := m.ImageConflict(context.Background()); got != tt.want {
				t.Errorf("conflict with %q, want %q", got, tt.want)
			}
		})
	}
}

func stubProxyAnswers(t *testing.T) {
	t.Helper()
	orig := proxyAnswers
	proxyAnswers = func(context.Context, string) bool { return true }
	t.Cleanup(func() { proxyAnswers = orig })
}
