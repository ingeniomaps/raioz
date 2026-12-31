package config

import (
	"strings"
	"testing"
)

// TestLoadYAML_ParsesVersionField verifies the new top-level `version:` is
// captured by the loader so downstream callers can branch on it.
func TestLoadYAML_ParsesVersionField(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/raioz.yaml"
	yamlText := `version: "1"
project: test
services:
  api:
    path: ./api
`
	if err := writeTestFile(path, yamlText); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg, err := LoadYAML(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Version != "1" {
		t.Errorf("expected Version=%q, got %q", "1", cfg.Version)
	}
}

// TestLoadYAML_VersionOmitted_StillLoads verifies backward compatibility:
// configs without `version:` still parse cleanly.
func TestLoadYAML_VersionOmitted_StillLoads(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/raioz.yaml"
	yamlText := `project: test
services:
  api:
    path: ./api
`
	if err := writeTestFile(path, yamlText); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg, err := LoadYAML(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Version != "" {
		t.Errorf("expected Version empty when omitted, got %q", cfg.Version)
	}
}

// TestLoadDepsFromYAML_MissingVersionEmitsWarning checks the warning
// surfaces through the public load path so CLI commands can print it.
func TestLoadDepsFromYAML_MissingVersionEmitsWarning(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/raioz.yaml"
	yamlText := `project: test
services:
  api:
    path: ./api
`
	if err := writeTestFile(path, yamlText); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, warnings, err := LoadDepsFromYAML(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "version:") && strings.Contains(w, "versioning") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected a version-related warning, got: %v", warnings)
	}
}

// TestLoadDepsFromYAML_VersionPresentNoWarning ensures we don't pester
// users who already declared the field.
func TestLoadDepsFromYAML_VersionPresentNoWarning(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/raioz.yaml"
	yamlText := `version: "1"
project: test
services:
  api:
    path: ./api
`
	if err := writeTestFile(path, yamlText); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, warnings, err := LoadDepsFromYAML(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for _, w := range warnings {
		if strings.Contains(w, "version:") {
			t.Errorf("unexpected version warning when field is present: %q", w)
		}
	}
}

// TestSchemaVersionWarnings_Direct exercises the helper in isolation so
// the warning text doesn't drift without a test catching it.
func TestSchemaVersionWarnings_Direct(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *RaiozConfig
		wantHit bool
	}{
		{"nil config", nil, false},
		{"missing version", &RaiozConfig{Project: "x"}, true},
		{"version set", &RaiozConfig{Project: "x", Version: "1"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := schemaVersionWarnings(tt.cfg)
			if tt.wantHit && len(got) == 0 {
				t.Error("expected a warning, got none")
			}
			if !tt.wantHit && len(got) != 0 {
				t.Errorf("expected no warnings, got: %v", got)
			}
		})
	}
}

// TestLoad_UnsupportedVersion guards ADR-031 on both loaders: a declared
// schema this binary does not implement stops the load.
func TestLoad_UnsupportedVersion(t *testing.T) {
	project := "project: test\nservices:\n  api:\n    path: ./api\n"
	meta := "kind: meta\nprojects:\n  - path: ./api\n"
	// A newer schema may give a known field another type; the version must
	// still be the error reported.
	reshaped := "project: test\nservices: [api]\n"
	tests := []struct {
		name, version, body, want string
	}{
		{"newer", `"2"`, project, "only supports"},
		{"newer, reshaped field", `"2"`, reshaped, "only supports"},
		{"older", `"0"`, project, "not a schema version"},
		{"semver-shaped", `"1.0"`, project, "not a schema version"},
		{"unquoted float", `1.0`, project, "not a schema version"},
		{"word", `"abc"`, project, "not a schema version"},
		{"negative", `"-1"`, project, "not a schema version"},
		{"meta, newer", `"2"`, meta, "only supports"},
		{"current", `"1"`, project, ""},
		{"current, unquoted", `1`, project, ""},
		{"meta, current", `"1"`, meta, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := t.TempDir() + "/raioz.yaml"
			if err := writeTestFile(path, "version: "+tt.version+"\n"+tt.body); err != nil {
				t.Fatalf("write: %v", err)
			}
			_, isMeta, err := LoadMetaConfig(path)
			if wantMeta := strings.HasPrefix(tt.body, "kind: meta"); isMeta != wantMeta {
				t.Fatalf("isMeta = %v, want %v (err %v)", isMeta, wantMeta, err)
			}
			if !isMeta {
				if err != nil {
					t.Fatalf("meta loader must leave the error to the project loader, got %v", err)
				}
				_, err = LoadYAML(path)
			}
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// TestSchemaVersionWarnings_CurrentNoWarning is the inverse of the
// mismatch test: declaring the current version explicitly produces
// nothing. Belt-and-suspenders against a typo in the helper that
// might warn unconditionally.
func TestSchemaVersionWarnings_CurrentNoWarning(t *testing.T) {
	got := schemaVersionWarnings(&RaiozConfig{
		Project: "x", Version: CurrentSchemaVersion,
	})
	if len(got) != 0 {
		t.Errorf("expected no warnings for current version, got: %v", got)
	}
}

// TestCompareSchemaVersion documents the helper's expected
// comparison semantics. Strings like "v1" or "1.0" are NOT valid —
// the schema number is an integer.
func TestCompareSchemaVersion(t *testing.T) {
	tests := []struct {
		declared, current string
		wantCmp           int
		wantOK            bool
	}{
		{"1", "1", 0, true},
		{"2", "1", 1, true},
		{"0", "1", -1, true},
		{"  3  ", "1", 1, true}, // whitespace tolerated
		{"abc", "1", 0, false},
		{"1", "abc", 0, false},
		{"-1", "1", 0, false},
		{"", "1", 0, false},
		{"1.0", "1", 0, false},
		{"v1", "1", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.declared+"_vs_"+tt.current, func(t *testing.T) {
			cmp, ok := compareSchemaVersion(tt.declared, tt.current)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if cmp != tt.wantCmp {
				t.Errorf("cmp = %d, want %d", cmp, tt.wantCmp)
			}
		})
	}
}
