package detect

import (
	"path/filepath"
	"testing"
)

func TestPortFromScripts(t *testing.T) {
	tests := []struct {
		name    string
		scripts map[string]string
		host    int
		image   int
	}{
		{"vitest is not vite, next wins",
			map[string]string{"build": "next build", "start": "next start", "test": "vitest run"}, 3000, 3000},
		{"vitest alone says nothing",
			map[string]string{"build": "tsc", "start": "node dist/main.js", "test": "vitest run"}, 0, 0},
		{"no launch script, vitest", map[string]string{"test": "vitest run"}, 0, 0},
		{"launch order depends on who runs it",
			map[string]string{"dev": "vite --port 4100", "start": "node s.js --port 4200"}, 4100, 4200},
		{"another tool's port is ignored",
			map[string]string{"dev": "vite", "storybook": "storybook dev -p 6006"}, 5173, 5173},
		{"--port=", map[string]string{"dev": "vite --port=4000"}, 4000, 4000},
		{"PORT=", map[string]string{"dev": "cross-env PORT=4001 node s.js"}, 4001, 4001},
		{"docker mapping is not a port", map[string]string{"dev": "docker run -p 5432:5432 pg && next dev"}, 3000, 3000},
		{"path and version", map[string]string{"dev": "node_modules/.bin/vite", "start": "npx vite@latest"}, 5173, 5173},
		{"vite build serves nothing", map[string]string{"start": "node s.js", "build": "vite build"}, 0, 0},
		{"vite preview", map[string]string{"start": "vite preview"}, 4173, 4173},
		{"build names the framework", map[string]string{"start": "node server.js", "build": "next build"}, 3000, 3000},
		{"dev variants", map[string]string{"dev": "run-p dev:*", "dev:web": "vite"}, 5173, 5173},
		{"angular", map[string]string{"start": "ng serve"}, 4200, 4200},
		{"angular cli", map[string]string{"start": "npx @angular/cli@17 serve"}, 4200, 4200},
		{"next as part of a word", map[string]string{"start": "node nextcloud.js"}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Repeated: the old code gave a different answer per run.
			for range 100 {
				if got := portFromScripts(tt.scripts, hostLaunchOrder); got != tt.host {
					t.Fatalf("host = %d, want %d", got, tt.host)
				}
				if got := portFromScripts(tt.scripts, imageLaunchOrder); got != tt.image {
					t.Fatalf("image = %d, want %d", got, tt.image)
				}
			}
		})
	}
}

func TestHasHotReload_WholeWords(t *testing.T) {
	for cmd, want := range map[string]bool{
		"vite": true, "vite --host": true, "vite dev": true, "next dev": true,
		"tsx watch s.ts": true, "electron-vite dev": true,
		"vitest run": false, "vite build": false, "next start": false,
	} {
		if got := hasHotReload(cmd); got != want {
			t.Errorf("hasHotReload(%q) = %v, want %v", cmd, got, want)
		}
	}
}

func TestDockerfileExposedPort(t *testing.T) {
	tests := []struct {
		name, content string
		want          int
	}{
		{"plain", "FROM node\nEXPOSE 3000\n", 3000},
		{"none", "FROM node\nCMD x\n", 0},
		{"lowest tcp", "FROM a\nEXPOSE 9229 3000/tcp 53/udp\n", 3000},
		{"range", "FROM a\nexpose 4000-4005\n", 4000},
		{"final stage only", "FROM a AS build\nEXPOSE 9999\nFROM b\nCOPY --from=build / /\n", 0},
		{"inherits an earlier stage", "FROM a AS Base\nEXPOSE 8080\nFROM base\nCMD x\n", 8080},
		{"arg default", "FROM a\nARG P=3005\nEXPOSE ${P}\n", 3005},
		{"global arg", "ARG P=3006\nFROM a\nARG P\nEXPOSE $P\n", 3006},
		{"env", "FROM a\nENV A=1 P=\"3007\"\nEXPOSE $P/tcp\n", 3007},
		{"old env form", "FROM a\nENV P 3008\nEXPOSE $P\n", 3008},
		{"inline default", "FROM a\nEXPOSE ${P:-3009}\n", 3009},
		{"unknown variable", "FROM a\nARG P\nEXPOSE $P\n", 0},
		{"continuation and comments", "FROM a\n# EXPOSE 1\nEXPOSE \\\n  # note\n  3010\n", 3010},
		{"windows line endings", "FROM a\r\nEXPOSE 3011\r\n", 3011},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Dockerfile")
			mustWrite(t, path, tt.content)
			if got := dockerfileExposedPort(path); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
	if got := dockerfileExposedPort(filepath.Join(t.TempDir(), "missing")); got != 0 {
		t.Errorf("missing file = %d, want 0", got)
	}
}
