package config

import (
	"slices"
	"testing"
)

func TestYAMLToDeps_PreUpScalar(t *testing.T) {
	cfg := &RaiozConfig{
		Project: "p",
		PreUp:   YAMLStringOrSlice{"make createdb"},
	}
	deps, err := YAMLToDeps(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(deps.PreUpHook, []string{"make createdb"}) {
		t.Errorf("PreUpHook = %q, want %q", deps.PreUpHook, "make createdb")
	}
	if len(deps.PreHook) != 0 {
		t.Errorf("preUp leaked into PreHook: %q", deps.PreHook)
	}
}

// Entries reach the executor as written: an `&&` inside one belongs to the
// user's command, not to the list.
func TestYAMLToDeps_PreUpListKeepsEntries(t *testing.T) {
	cfg := &RaiozConfig{
		Project: "p",
		PreUp:   YAMLStringOrSlice{"cd db && make createdb", "make seed"},
	}
	deps, err := YAMLToDeps(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"cd db && make createdb", "make seed"}
	if !slices.Equal(deps.PreUpHook, want) {
		t.Errorf("PreUpHook = %q, want %q", deps.PreUpHook, want)
	}
}

func TestYAMLToDeps_PreAndPreUpCoexist(t *testing.T) {
	cfg := &RaiozConfig{
		Project: "p",
		Pre:     YAMLStringOrSlice{"./scripts/fetch-secrets.sh"},
		PreUp:   YAMLStringOrSlice{"make createdb"},
	}
	deps, err := YAMLToDeps(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(deps.PreHook, []string{"./scripts/fetch-secrets.sh"}) {
		t.Errorf("PreHook = %q, want fetch-secrets.sh", deps.PreHook)
	}
	if !slices.Equal(deps.PreUpHook, []string{"make createdb"}) {
		t.Errorf("PreUpHook = %q, want make createdb", deps.PreUpHook)
	}
}
