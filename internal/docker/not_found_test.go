package docker

import (
	"context"
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"

	"raioz/internal/runtime"
)

// fakeRuntime swaps the container runtime for a shell script.
func fakeRuntime(t *testing.T, script string) {
	t.Helper()
	if goruntime.GOOS == "windows" {
		t.Skip("fake binary scripts are POSIX-only")
	}
	path := filepath.Join(t.TempDir(), "podman")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	prev := runtime.Binary()
	runtime.SetBinary(path)
	t.Cleanup(func() { runtime.SetBinary(prev) })
}

func TestMissingObjects(t *testing.T) {
	checks := map[string]func() (bool, error){
		"image":   func() (bool, error) { return ImageExistsWithContext(context.Background(), "x") },
		"volume":  func() (bool, error) { return VolumeExistsWithContext(context.Background(), "x") },
		"network": func() (bool, error) { return NetworkExistsWithContext(context.Background(), "x") },
	}
	// What podman 5.7 and docker 27 print for each.
	missing := map[string][]string{
		"image":   {"echo 'Error: x: image not known' >&2; exit 125", "exit 1"},
		"volume":  {"echo 'Error: no such volume x' >&2; exit 125", "exit 1"},
		"network": {"echo 'Error: unable to find x: network not found' >&2; exit 125", "exit 1"},
	}
	for kind, check := range checks {
		for _, script := range missing[kind] {
			fakeRuntime(t, script)
			if exists, err := check(); exists || err != nil {
				t.Errorf("%s, %q: got (%v, %v), want missing", kind, script, exists, err)
			}
		}
		fakeRuntime(t, "echo 'Error: cannot connect' >&2; exit 125")
		if _, err := check(); err == nil {
			t.Errorf("%s: a runtime failure must not read as missing", kind)
		}
	}
}

func TestIdentifyPortOccupant_WithoutPublishFilter(t *testing.T) {
	fakeRuntime(t, `case "$*" in
*publish=*) echo "Error: publish is an invalid filter" >&2; exit 125;;
ps*) printf 'other\tid1\t0.0.0.0:80->80/tcp\nmine\tid2\t0.0.0.0:6380->6379/tcp\n';;
*) exit 125;;
esac`)
	got := IdentifyPortOccupant(context.Background(), 6380)
	if got.ContainerName != "mine" || got.ContainerID != "id2" {
		t.Errorf("occupant = %+v, want the container mine", got)
	}
	if got := IdentifyPortOccupant(context.Background(), 9999); got.IsDocker {
		t.Errorf("free port reported as held by %q", got.ContainerName)
	}
}
