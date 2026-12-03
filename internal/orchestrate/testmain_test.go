package orchestrate

import (
	"context"
	"errors"
	"os"
	"testing"
)

// TestMain redirects raioz's state dir into a throwaway directory for the
// whole package. Host service logs live under naming.LogDir, which resolves
// through RaiozStateDir — without this, every test that starts a host
// service would drop a log inside the developer's real
// ~/.local/state/raioz/logs/<test project name>/ and leave it there.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "raioz-orchestrate-test-")
	if err != nil {
		panic("create temp state dir: " + err.Error())
	}
	if err := os.Setenv("RAIOZ_HOME", dir); err != nil {
		panic("set RAIOZ_HOME: " + err.Error())
	}
	// The missing-compose fallback of ImageRunner.Stop would inspect and
	// remove real containers; tests that need it stub these per test.
	containerLabelFn = func(context.Context, string, string) (string, error) { return "", nil }
	removeContainerFn = func(context.Context, string) error {
		return errors.New("removing containers is disabled in tests; stub removeContainerFn")
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
