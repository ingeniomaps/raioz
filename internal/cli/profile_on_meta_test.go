package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectProfileOnMeta(t *testing.T) {
	write := func(body string) string {
		path := filepath.Join(t.TempDir(), "raioz.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	meta := write("version: \"1\"\nkind: meta\nworkspace: w\nprojects:\n  - name: a\n    path: ./a\n")
	project := write("version: \"1\"\nproject: p\n")
	tests := []struct {
		name, path, profile string
		wantErr             bool
	}{
		{"meta with profile", meta, "front", true},
		{"meta without profile", meta, "", false},
		{"project with profile", project, "front", false},
		{"no config", "", "front", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := rejectProfileOnMeta(tt.path, tt.profile); (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
