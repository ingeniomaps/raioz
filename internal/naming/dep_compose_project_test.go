package naming

import "testing"

// TestDepComposeProjectNameFor locks in the shared-vs-per-project
// compose scope: a workspace-shared dep drops the project segment so every
// consumer agrees on one project (the last-one-out teardown then matches),
// while a per-project dep keeps the segment to avoid --remove-orphans
// sweeping another project's same-named dep.
func TestDepComposeProjectNameFor(t *testing.T) {
	SetPrefix("initech")
	defer SetPrefix("")

	if got := DepComposeProjectNameFor("observability", "cache", true); got != "initech-dep-cache" {
		t.Errorf("shared: got %q, want initech-dep-cache", got)
	}
	if got := SharedDepComposeProjectName("cache"); got != "initech-dep-cache" {
		t.Errorf("SharedDepComposeProjectName: got %q, want initech-dep-cache", got)
	}
	if got := DepComposeProjectNameFor("observability", "cache", false); got != "initech-observability-dep-cache" {
		t.Errorf("per-project: got %q, want initech-observability-dep-cache", got)
	}
}
