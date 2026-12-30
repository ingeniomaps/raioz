package fingerprint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChanged(t *testing.T) {
	own := map[string]string{"command": "make start"}
	base := Of(own, map[string]string{"API_URL": "a", "DB_URL": "d"})

	tests := []struct {
		name            string
		running, wanted string
		want            bool
	}{
		{"identical", base, Of(own, map[string]string{"DB_URL": "d", "API_URL": "a"}), false},
		{"own setting differs", base, Of(map[string]string{"command": "npm start"}, nil), true},
		{"own setting added", base, Of(map[string]string{"command": "make start", "env.X": "1"}, nil), true},
		{"shared variable moved", base, Of(own, map[string]string{"API_URL": "b"}), true},
		{"variable appears", base, Of(own, map[string]string{"API_URL": "a", "DB_URL": "d", "NEW": "n"}), false},
		{"variable missing", base, Of(own, map[string]string{"API_URL": "a"}), false},
		{"nothing recorded", "", base, false},
		{"another scheme", "0:aa:", base, false},
		{"nothing wanted", base, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Changed(tt.running, tt.wanted); got != tt.want {
				t.Errorf("Changed(%q, %q) = %v, want %v", tt.running, tt.wanted, got, tt.want)
			}
		})
	}
}

func TestOf_KeyAndValueDoNotRunTogether(t *testing.T) {
	if Of(map[string]string{"a": "bc"}, nil) == Of(map[string]string{"ab": "c"}, nil) {
		t.Error("different settings share a fingerprint")
	}
}

func TestFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return File(p)
	}
	base := write("a", "A=1\nB=2\n")
	if got := write("b", "# note\nA=1  \r\n\n  # more\nB=2"); got != base {
		t.Error("comments and blank lines read as a change")
	}
	if got := write("c", "A=1\nB=3\n"); got == base {
		t.Error("a different value reads as the same")
	}
	if got := File(filepath.Join(dir, "missing")); got == base || got == "" {
		t.Errorf("missing file = %q", got)
	}
}
