package upcase

import (
	"context"
	"errors"
	"net"
	"os"
	"slices"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/mocks"
	"raioz/internal/naming"
	"raioz/internal/state"
)

type fakeLabelLookup map[string][]string

func (fakeLabelLookup) Exists(context.Context, string) (bool, error) { return false, nil }
func (f fakeLabelLookup) FindByLabels(_ context.Context, labels map[string]string) []string {
	return f[labels[naming.LabelService]]
}

func TestKeepOmittedRoutes(t *testing.T) {
	dir := t.TempDir()
	if err := state.SaveLocalState(dir, &models.LocalState{
		HostPIDs: map[string]int{"process": os.Getpid()},
	}); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	busy := listener.Addr().(*net.TCPAddr).Port

	route := func(name, target string, port int) interfaces.ProxyRoute {
		return interfaces.ProxyRoute{ServiceName: name, Hostname: name, Target: target, Port: port}
	}
	renamed := route("renamed", hostGatewayTarget, busy)
	renamed.Hostname = "api"

	tests := []struct {
		name    string
		omitted bool
		route   interfaces.ProxyRoute
		want    bool
	}{
		{"live process", true, route("process", hostGatewayTarget, 0), true},
		{"port still answers", true, route("launcher", hostGatewayTarget, busy), true},
		{"dead process", true, route("dead", hostGatewayTarget, 0), false},
		{"running container", true, route("box", "box-running", 80), true},
		{"compose service found by label", true, route("stack", "alias", 80), true},
		{"stopped container", true, route("stopped", "box-exited", 80), false},
		{"unknown container", true, route("gone", "nothing", 80), false},
		{"docker does not answer", true, route("doubt", "box-error", 80), true},
		{"no longer declared", false, route("box", "box-running", 80), false},
		{"hostname taken by this run", true, renamed, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pm := &mocks.MockProxyManager{PersistedRoutesFunc: func(string) []interfaces.ProxyRoute {
				return []interfaces.ProxyRoute{tt.route}
			}}
			uc := &UseCase{deps: &Dependencies{ProxyManager: pm, DockerRunner: &mocks.MockDockerRunner{
				GetContainerStatusByNameFunc: func(_ context.Context, name string) (string, error) {
					switch name {
					case "box-running", "stack-web-1":
						return "running", nil
					case "box-exited":
						return "exited", nil
					case "box-error":
						return "", errors.New("daemon down")
					}
					return "", nil
				},
			}}}
			deps := &models.Deps{ProjectRoot: dir, Omitted: []string{"other"}}
			if tt.omitted {
				deps.Omitted = append(deps.Omitted, tt.route.ServiceName)
			}
			uc.keepOmittedRoutes(context.Background(), fakeLabelLookup{"stack": {"stack-web-1"}}, deps,
				[]interfaces.ProxyRoute{{ServiceName: "api", Hostname: "api"}}, "net")
			if got := len(pm.AddedRoutes) == 1; got != tt.want {
				t.Errorf("kept = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOmittedNames(t *testing.T) {
	all := &models.Deps{
		Services: map[string]models.Service{"api": {}, "web": {}},
		Infra:    map[string]models.InfraEntry{"db": {}, "cache": {}},
	}
	part := &models.Deps{
		Services: map[string]models.Service{"api": {}},
		Infra:    map[string]models.InfraEntry{"db": {}},
	}
	got := omittedNames(all, part)
	slices.Sort(got)
	if !slices.Equal(got, []string{"cache", "web"}) {
		t.Errorf("omitted = %v", got)
	}
	if got := omittedNames(all, all); len(got) != 0 {
		t.Errorf("a full run omits nothing, got %v", got)
	}
}
