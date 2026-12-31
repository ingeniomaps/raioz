package cli

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"raioz/internal/app"
)

func TestReportError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"plain error", errors.New("boom"), 1},
		{"exec keeps its code", fmt.Errorf("w: %w", &app.ExitCodeError{Code: 7, Err: errors.New("boom")}), 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if got := reportError(&out, tt.err); got != tt.want {
				t.Errorf("code = %d, want %d", got, tt.want)
			}
			if !strings.Contains(out.String(), "boom") {
				t.Errorf("error not printed: %q", out.String())
			}
		})
	}
}
