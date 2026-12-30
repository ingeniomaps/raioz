package models

import (
	"encoding/json"
	"fmt"
)

// HookCommands are the entries of a `pre:`, `preUp:` or `post:` hook, in
// order. Each entry is a whole shell command and is never taken apart.
type HookCommands []string

// UnmarshalJSON accepts a list, or the single string older configs and
// state files carry.
func (h *HookCommands) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*h = nil
		if single != "" {
			*h = HookCommands{single}
		}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("a hook must be a string or a list of strings: %w", err)
	}
	*h = list
	return nil
}
