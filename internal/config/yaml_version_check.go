package config

import (
	"strconv"
	"strings"

	raiozerrors "raioz/internal/errors"
	"raioz/internal/i18n"

	"gopkg.in/yaml.v3"
)

// yamlHead holds the fields that decide how the rest of the file is read.
type yamlHead struct {
	Version string `yaml:"version"`
	Kind    string `yaml:"kind"`
}

// readYAMLHead runs before the full parse: a newer schema may change a field's
// type, and that error would hide the real cause. A file that does not parse
// yields an empty head and is reported by the full parse.
func readYAMLHead(data []byte) yamlHead {
	var head yamlHead
	if err := yaml.Unmarshal(data, &head); err != nil {
		return yamlHead{}
	}
	return head
}

// checkSchemaVersion refuses a declared schema this binary does not implement
// (ADR-031). An absent version is accepted; schemaVersionWarnings nudges.
func checkSchemaVersion(path, declared string) error {
	if declared == "" {
		return nil
	}
	cmp, ok := compareSchemaVersion(declared, CurrentSchemaVersion)
	if ok && cmp == 0 {
		return nil
	}
	msg := i18n.T("error.schema_version_unknown", declared, CurrentSchemaVersion)
	hint := i18n.T("error.schema_version_unknown.suggestion", CurrentSchemaVersion)
	if ok && cmp > 0 {
		msg = i18n.T("error.schema_version_newer", declared, CurrentSchemaVersion)
		hint = i18n.T("error.schema_version_newer.suggestion")
	}
	return raiozerrors.New(raiozerrors.ErrCodeSchemaValidation, msg).
		WithContext("path", path).
		WithSuggestion(hint)
}

// schemaVersionWarnings suggests declaring the version when it is missing.
func schemaVersionWarnings(cfg *RaiozConfig) []string {
	if cfg == nil || cfg.Version != "" {
		return nil
	}
	return []string{i18n.T("warning.version_missing", CurrentSchemaVersion)}
}

// compareSchemaVersion parses both values as non-negative integers and
// returns -1 / 0 / +1 like strings.Compare. The boolean is false when either
// value is not an integer: "1.0" and "v1" fail by design.
func compareSchemaVersion(declared, current string) (int, bool) {
	d, err := strconv.Atoi(strings.TrimSpace(declared))
	if err != nil || d < 0 {
		return 0, false
	}
	c, err := strconv.Atoi(strings.TrimSpace(current))
	if err != nil || c < 0 {
		return 0, false
	}
	switch {
	case d < c:
		return -1, true
	case d > c:
		return 1, true
	}
	return 0, true
}
