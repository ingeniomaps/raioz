package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func writeLegacy(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".raioz.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadLegacyJSON(t *testing.T) {
	deps, err := loadLegacyJSON(writeLegacy(t, `{
		"schemaVersion": "1.0",
		"workspace": "acme",
		"project": {"name": "shop", "network": "old-net"},
		"services": {
			"api": {
				"source": {"kind": "git", "repo": "git@example.com:t/r.git", "branch": "main", "path": "services/api"},
				"dependsOn": ["db"]
			}
		},
		"infra": {"db": {"image": "postgres", "tag": "15", "ports": ["5432"]}},
		"env": {"useGlobal": true, "files": []}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if deps.Project.Name != "shop" || deps.Workspace != "acme" {
		t.Errorf("project/workspace = %q/%q", deps.Project.Name, deps.Workspace)
	}
	if got := deps.Services["api"]; got.Source.Branch != "main" || len(got.GetDependsOn()) != 1 {
		t.Errorf("api = %+v", got)
	}
	if db := deps.Infra["db"]; db.Inline == nil || db.Inline.Tag != "15" {
		t.Errorf("db = %+v", db)
	}
}

func TestLoadLegacyJSON_Network(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"inside project", `{"project": {"name": "p", "network": "old"}}`, "old"},
		{"root wins", `{"project": {"name": "p", "network": "old"}, "network": "root"}`, "root"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps, err := loadLegacyJSON(writeLegacy(t, tt.content))
			if err != nil {
				t.Fatal(err)
			}
			if deps.Network.Name != tt.want {
				t.Errorf("network = %q, want %q", deps.Network.Name, tt.want)
			}
		})
	}
}

func TestLoadLegacyJSON_Errors(t *testing.T) {
	for name, content := range map[string]string{
		"empty": "", "malformed": "{ invalid }", "truncated": `{"project": {`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadLegacyJSON(writeLegacy(t, content)); err == nil {
				t.Error("expected an error")
			}
		})
	}
	if _, err := loadLegacyJSON(filepath.Join(t.TempDir(), "none.json")); err == nil {
		t.Error("expected an error for a missing file")
	}
}
