package models

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestHookCommandsJSON(t *testing.T) {
	tests := []struct {
		in   string
		want HookCommands
	}{
		{`"cd a && make"`, HookCommands{"cd a && make"}},
		{`["cd a && make", "b"]`, HookCommands{"cd a && make", "b"}},
		{`""`, nil},
		{`null`, nil},
	}
	for _, tt := range tests {
		var got HookCommands
		if err := json.Unmarshal([]byte(tt.in), &got); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("%s = %q, %v; want %q", tt.in, got, err, tt.want)
		}
		out, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		var again HookCommands
		if err := json.Unmarshal(out, &again); err != nil || !slices.Equal(again, tt.want) {
			t.Errorf("%s does not survive a round trip: %q, %v", tt.in, again, err)
		}
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), new(HookCommands)); err == nil {
		t.Error("an object is not a hook")
	}
}
