// Package fingerprint summarizes the configuration something was started
// with, so a later `up` can tell whether what is running still matches what
// raioz.yaml asks for. See ADR-052.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"sort"
	"strings"
)

// scheme prefixes every fingerprint. Bump it when the inputs change: a
// fingerprint of another scheme is not comparable and counts as unchanged,
// so upgrading raioz never restarts anything by itself.
const scheme = "1"

// Of builds a fingerprint. own is what the entry declares for itself: any
// difference in it is a change. env is what raioz worked out for it; each
// variable is kept apart because the set depends on what else is in the run.
func Of(own, env map[string]string) string {
	h := sha256.New()
	for _, k := range sortedKeys(own) {
		h.Write([]byte(k + "\x00" + own[k] + "\x00"))
	}
	vars := make([]string, 0, len(env))
	for _, k := range sortedKeys(env) {
		sum := sha256.Sum256([]byte(env[k]))
		vars = append(vars, k+"="+hex.EncodeToString(sum[:4]))
	}
	return scheme + ":" + hex.EncodeToString(h.Sum(nil)[:8]) + ":" + strings.Join(vars, ",")
}

// Changed reports whether wanted differs from the fingerprint something is
// running with. A missing or foreign one says nothing, and is not a change.
//
// A variable only one side has is not a change either: `up api` works out
// fewer of them than a full `up`, and a dependency added for one service
// must not restart the others.
func Changed(running, wanted string) bool {
	runningOwn, runningEnv, ok := parse(running)
	if !ok {
		return false
	}
	wantedOwn, wantedEnv, ok := parse(wanted)
	if !ok {
		return false
	}
	if runningOwn != wantedOwn {
		return true
	}
	for k, v := range wantedEnv {
		if had, known := runningEnv[k]; known && had != v {
			return true
		}
	}
	return false
}

// File summarizes the lines of a file that carry a value, so rewriting it
// with another comment or a blank line more does not read as a change.
func File(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "unreadable"
	}
	h := sha256.New()
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if trimmed := strings.TrimSpace(line); trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		h.Write([]byte(line + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func parse(s string) (own string, env map[string]string, ok bool) {
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 || parts[0] != scheme {
		return "", nil, false
	}
	env = map[string]string{}
	for _, pair := range strings.Split(parts[2], ",") {
		if k, v, found := strings.Cut(pair, "="); found {
			env[k] = v
		}
	}
	return parts[1], env, true
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
