package proxy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
)

func TestStart_RunningProxyLearnsNewHostnames(t *testing.T) {
	const pinned = `{"net":{"IPAMConfig":{"IPv4Address":"10.9.1.1"},"Aliases":["web.acme.test"]}}`
	const connect = "network connect --ip 10.9.1.1 --alias api.acme.test --alias web.acme.test net "
	tests := []struct {
		name, networks, failing string
		want, reject            []string
	}{
		{
			"a missing hostname reconnects", pinned, "",
			[]string{"network disconnect net", connect, "caddy reload"}, []string{"rm -f", "run -d"},
		},
		{
			"nothing missing leaves the network alone",
			`{"net":{"IPAMConfig":null,"Aliases":["old.acme.test","web.acme.test","api.acme.test"]}}`, "",
			[]string{"caddy reload"}, []string{"network ", "rm -f"},
		},
		{
			"an address Docker chose is not pinned", `{"net":{"IPAMConfig":null,"Aliases":null}}`, "",
			[]string{"network connect --alias"}, []string{"--ip"},
		},
		{
			"off the network it only connects", `{}`, "",
			[]string{"network connect", "caddy reload"}, []string{"disconnect"},
		},
		{
			"failed disconnect keeps serving", pinned, "disconnect",
			[]string{"caddy reload"}, []string{"network connect", "rm -f"},
		},
		{
			"failed connect recreates", pinned, "connect",
			[]string{"rm -f", "run -d", "--ip 10.9.1.1"}, []string{"caddy reload"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withHome(t)
			withFreePortsForProxy(t)
			stubProxyAnswers(t)
			log := filepath.Join(t.TempDir(), "calls")
			withFakeRuntime(t, writeFakeBinary(t, t.TempDir(), "docker", `#!/bin/sh
echo "$*" >> `+log+`
case "$1 $2 $3" in
  "network `+tt.failing+` "*) exit 1 ;;
  "inspect "*State*) echo running ;;
  "inspect "*Config.Image*) echo `+models.DefaultProxyImage+` ;;
  "inspect "*Networks*) echo '`+tt.networks+`' ;;
esac
exit 0
`))
			m := NewManager("")
			m.Configure(interfaces.ProxyConfig{
				ProjectName: "shop", TLSMode: interfaces.TLSModeACME, Domain: "acme.test",
			})
			for _, h := range []string{"web", "api"} {
				_ = m.AddRoute(context.Background(), interfaces.ProxyRoute{
					ServiceName: h, Hostname: h, Target: h, Port: 1,
				})
			}
			if err := m.Start(context.Background(), "net"); err != nil {
				t.Fatal(err)
			}
			out, _ := os.ReadFile(log)
			for _, w := range tt.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, r := range tt.reject {
				if strings.Contains(string(out), r) {
					t.Errorf("unexpected %q in:\n%s", r, out)
				}
			}
		})
	}
}
