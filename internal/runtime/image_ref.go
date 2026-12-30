package runtime

import (
	"path/filepath"
	"strings"
)

// PullRef returns the name to download an image by. Docker completes a short
// name ("caddy:2") with Docker Hub; podman refuses it unless the machine
// lists search registries, so there the registry is spelled out. Once pulled,
// podman finds the image by its short name too.
func PullRef(image string) string {
	if !strings.HasPrefix(filepath.Base(binary), "podman") {
		return image
	}
	first, _, hasPath := strings.Cut(image, "/")
	switch {
	case !hasPath:
		return "docker.io/library/" + image
	case strings.ContainsAny(first, ".:") || first == "localhost":
		return image // names its registry already
	default:
		return "docker.io/" + image
	}
}
