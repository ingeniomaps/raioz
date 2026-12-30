package docker

import (
	"errors"
	"os/exec"
	"strings"
)

// isNotFound reports whether a failed inspect means the object does not
// exist. Docker and nerdctl exit 1; podman exits 125, the code it uses for
// every failure, so there only its message tells. The command must have run
// through Output, which is what keeps stderr on the error.
func isNotFound(err error) bool {
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		return false
	}
	return exitError.ExitCode() == 1 || saysNotFound(string(exitError.Stderr))
}

// saysNotFound recognizes how each runtime words a missing object.
func saysNotFound(output string) bool {
	text := strings.ToLower(output)
	for _, phrase := range []string{"no such ", "image not known", "network not found"} {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}
