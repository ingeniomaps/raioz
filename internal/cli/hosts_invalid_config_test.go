package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHosts_ReportsConfigThatDoesNotLoad(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	yaml := "version: \"99\"\nproject: test\nservices:\n  api:\n    path: ./api\n"
	if err := os.WriteFile("raioz.yaml", []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	// Something autodetection would pick up.
	if err := os.Mkdir("api", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("api", "package.json"), []byte(`{"name":"api"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	err := hostsCmd.RunE(hostsCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "99") {
		t.Fatalf("error = %v, want the reason raioz.yaml does not load", err)
	}
}
