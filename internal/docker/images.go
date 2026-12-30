package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"raioz/internal/domain/models"
	exectimeout "raioz/internal/exec"
	"raioz/internal/logging"
	"raioz/internal/resilience"
	"raioz/internal/runtime"
)

// ImageExistsWithContext checks if a Docker image exists locally with context support
func ImageExistsWithContext(ctx context.Context, image string) (bool, error) {
	// Create context with timeout
	timeoutCtx, cancel := exectimeout.WithTimeoutFromContext(ctx, exectimeout.DockerInspectTimeout)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, runtime.Binary(), "image", "inspect", image)
	err := cmd.Run()

	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
			// Image not found
			return false, nil
		}
		if exectimeout.IsTimeoutError(timeoutCtx, err) {
			return false, fmt.Errorf("image inspect timed out after %v", exectimeout.DockerInspectTimeout)
		}
		return false, fmt.Errorf("failed to inspect image: %w", err)
	}

	return true, nil
}

// PullImageWithContext pulls a Docker image with context support
func PullImageWithContext(ctx context.Context, image string) error {
	logging.Info("Pulling Docker image", "image", image)

	retryConfig := resilience.DockerRetryConfig()

	pullOp := fmt.Sprintf("docker pull %s", image)
	return resilience.RetryWithContext(ctx, retryConfig, pullOp, func(ctx context.Context) error {
		timeoutCtx, cancel := exectimeout.WithTimeoutFromContext(ctx, exectimeout.DockerPullTimeout)
		defer cancel()

		cmd := exec.CommandContext(timeoutCtx, runtime.Binary(), "pull", image)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		return exectimeout.HandleTimeoutError(timeoutCtx, err, "docker pull", exectimeout.DockerPullTimeout)
	})
}

// EnsureImageWithContext ensures that a Docker image exists locally, pulling it if necessary, with context support
func EnsureImageWithContext(ctx context.Context, image string) error {
	exists, err := ImageExistsWithContext(ctx, image)
	if err != nil {
		return fmt.Errorf("failed to check image existence: %w", err)
	}

	if exists {
		return nil // Image already exists
	}

	// Image doesn't exist, pull it
	if err := PullImageWithContext(ctx, image); err != nil {
		return fmt.Errorf("failed to pull image '%s': %w", image, err)
	}

	return nil
}

// BuildImageName constructs the full image name from image and tag
func BuildImageName(image string, tag string) string {
	if tag == "" {
		return image
	}
	return fmt.Sprintf("%s:%s", image, tag)
}

// ValidateServiceImagesWithContext validates all images for services with source.kind == "image" with context support
func ValidateServiceImagesWithContext(ctx context.Context, deps *models.Deps) error {
	for name, svc := range deps.Services {
		if svc.Source.Kind == "image" {
			image := BuildImageName(svc.Source.Image, svc.Source.Tag)
			if err := EnsureImageWithContext(ctx, image); err != nil {
				return fmt.Errorf("service %s: %w", name, err)
			}
		}
	}
	return nil
}

// ValidateInfraImagesWithContext validates all images for infra with context support
func ValidateInfraImagesWithContext(ctx context.Context, deps *models.Deps) error {
	for name, entry := range deps.Infra {
		if entry.Inline == nil {
			continue
		}
		// Compose-mode deps delegate image management to the user's
		// compose file — `docker compose up` pulls whatever the fragment
		// declares. Skip raioz's own pre-flight pull so we don't try to
		// pull an empty `:latest` reference.
		if len(entry.Inline.Compose) > 0 {
			continue
		}
		// Sibling-project deps (ADR-008 mode A) have no local image —
		// the sibling raioz project owns its own runtime. Mode B
		// (`siblingProject:` + `image:`) keeps the image so the fallback
		// path can still pre-pull when raioz can't reach the sibling.
		if entry.Inline.Project != "" {
			continue
		}
		image := BuildImageName(entry.Inline.Image, entry.Inline.Tag)
		if err := EnsureImageWithContext(ctx, image); err != nil {
			return fmt.Errorf("infra %s: %w", name, err)
		}
	}
	return nil
}

// ValidateAllImages validates all images (services and infra) before compose generation
func ValidateAllImages(deps *models.Deps) error {
	return ValidateAllImagesWithContext(context.Background(), deps)
}

// ValidateAllImagesWithContext validates all images (services and infra) before compose generation with context support
func ValidateAllImagesWithContext(ctx context.Context, deps *models.Deps) error {
	// Validate service images
	if err := ValidateServiceImagesWithContext(ctx, deps); err != nil {
		return fmt.Errorf("service image validation failed: %w", err)
	}

	// Validate infra images
	if err := ValidateInfraImagesWithContext(ctx, deps); err != nil {
		return fmt.Errorf("infra image validation failed: %w", err)
	}

	return nil
}

// exposedPortCache memoizes ExposedPorts lookups for the lifetime of the
// process. Image contents don't change mid-session, so a simple map keyed
// by the full image reference is enough — no TTL, no eviction.
var exposedPortCache sync.Map // map[string]exposedPortEntry

type exposedPortEntry struct {
	port int   // lowest
	all  []int // every TCP port, sorted
	err  error
}

// GetImageExposedPort returns the first TCP port declared via EXPOSE in the
// image's manifest, or 0 + error when no TCP port is declared, the image is
// not present locally, or docker inspect fails. Results are cached per
// image reference.
//
// Pure inspect — does not pull. Callers that need the image present must
// call EnsureImage first.
func GetImageExposedPort(ctx context.Context, image string) (int, error) {
	entry := exposedPorts(ctx, image)
	return entry.port, entry.err
}

// PickImageExposedPort is GetImageExposedPort for a caller that already has
// a port in mind: it answers preferred when the image exposes it, and the
// lowest one otherwise.
func PickImageExposedPort(ctx context.Context, image string, preferred int) (int, error) {
	entry := exposedPorts(ctx, image)
	if entry.err == nil && slices.Contains(entry.all, preferred) {
		return preferred, nil
	}
	return entry.port, entry.err
}

func exposedPorts(ctx context.Context, image string) exposedPortEntry {
	if cached, ok := exposedPortCache.Load(image); ok {
		return cached.(exposedPortEntry)
	}
	entry := exposedPortEntry{}
	entry.all, entry.err = inspectExposedPorts(ctx, image)
	if entry.err == nil {
		entry.port = entry.all[0]
	}
	exposedPortCache.Store(image, entry)
	return entry
}

// ForgetImageExposedPort drops what is cached for an image raioz has just
// built: the tag now names another image, or one that did not exist when it
// was first looked up.
func ForgetImageExposedPort(image string) {
	exposedPortCache.Delete(image)
}

func inspectExposedPorts(ctx context.Context, image string) ([]int, error) {
	timeoutCtx, cancel := exectimeout.WithTimeoutFromContext(ctx, exectimeout.DockerInspectTimeout)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, runtime.Binary(),
		"image", "inspect", image,
		"--format", "{{json .Config.ExposedPorts}}")
	output, err := cmd.Output()
	if err != nil {
		if exectimeout.IsTimeoutError(timeoutCtx, err) {
			return nil, fmt.Errorf("image inspect timed out after %v", exectimeout.DockerInspectTimeout)
		}
		return nil, fmt.Errorf("image inspect failed: %w", err)
	}

	return parseAllExposedPorts(strings.TrimSpace(string(output)))
}

// parseAllExposedPorts accepts the JSON docker emits for
// `.Config.ExposedPorts` (e.g. `{"5432/tcp":{},"5432/udp":{}}`, `{}`, or
// `null`) and returns its TCP ports in ascending order. Lowest-first keeps
// the choice deterministic for images that expose several ports (pgAdmin:
// 80 + 443 → picks 80).
func parseAllExposedPorts(raw string) ([]int, error) {
	if raw == "" || raw == "null" || raw == "{}" {
		return nil, fmt.Errorf("no ExposedPorts declared")
	}

	var ports map[string]struct{}
	if err := json.Unmarshal([]byte(raw), &ports); err != nil {
		return nil, fmt.Errorf("unmarshal ExposedPorts: %w", err)
	}

	var tcp []int
	for key := range ports {
		proto := "tcp"
		portStr := key
		if idx := strings.Index(key, "/"); idx >= 0 {
			portStr = key[:idx]
			proto = key[idx+1:]
		}
		if proto != "tcp" {
			continue
		}
		p, err := strconv.Atoi(portStr)
		if err != nil || p <= 0 {
			continue
		}
		tcp = append(tcp, p)
	}
	if len(tcp) == 0 {
		return nil, fmt.Errorf("no TCP port in ExposedPorts")
	}
	sort.Ints(tcp)
	return tcp, nil
}
