package config

import (
	"sort"
	"strings"

	"raioz/internal/i18n"
)

// checkImagePinning returns a warning string when image is not pinned
// to a specific tag, "" otherwise. ADR-036 hygiene rule H3: a dep
// pulled at :latest (implicit or explicit) drifts across machines and
// over time; raioz nudges the user toward a stable tag or digest.
//
// Empty image is treated as pinned by omission — it's typically a
// compose-backed dep where the tag lives in the compose file.
func checkImagePinning(depName, image string) string {
	if image == "" {
		return ""
	}
	switch tag := floatingTag(image); tag {
	case "":
		return ""
	case "latest":
		return i18n.T("warning.image_latest", depName, image)
	default:
		return i18n.T("warning.image_no_tag", depName, image)
	}
}

// floatingTag returns "latest" for an explicit :latest, "none" when image
// has no tag, and "" when a tag or a digest pins it.
//
// Registry host:port prefixes are handled: the tag lives in the last
// "/"-separated segment, so "registry:5000/foo/bar" has no tag.
func floatingTag(image string) string {
	if strings.Contains(image, "@sha256:") {
		return ""
	}
	last := image[strings.LastIndex(image, "/")+1:]
	_, tag, tagged := strings.Cut(last, ":")
	switch {
	case !tagged:
		return "none"
	case tag == "latest":
		return "latest"
	}
	return ""
}

// imagePinningWarnings checks proxy.image, then cfg.Deps in sorted name order, and
// accumulates H3 warnings. Sorted iteration keeps caller output and
// tests deterministic; map iteration order in Go is randomized.
func imagePinningWarnings(cfg *RaiozConfig) []string {
	if cfg == nil {
		return nil
	}
	names := make([]string, 0, len(cfg.Deps))
	for name := range cfg.Deps {
		names = append(names, name)
	}
	sort.Strings(names)
	var warnings []string
	if cfg.Proxy != nil && cfg.Proxy.Image != "" && floatingTag(cfg.Proxy.Image) != "" {
		warnings = append(warnings, i18n.T("warning.proxy_image_floating", cfg.Proxy.Image))
	}
	for _, name := range names {
		if w := checkImagePinning(name, cfg.Deps[name].Image); w != "" {
			warnings = append(warnings, w)
		}
	}
	return warnings
}
