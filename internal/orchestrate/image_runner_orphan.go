package orchestrate

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"raioz/internal/docker"
	"raioz/internal/domain/interfaces"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/runtime"
)

// composeProjectLabel is the label docker compose stamps with the project
// scope a container was created under.
const composeProjectLabel = "com.docker.compose.project"

// Package vars so tests can observe the fallback without a docker daemon.
var (
	containerLabelFn  = docker.GetContainerLabel
	removeContainerFn = func(ctx context.Context, name string) error {
		out, err := exec.CommandContext(ctx, runtime.Binary(), "rm", "-f", "-v", name).CombinedOutput()
		if err != nil {
			return fmt.Errorf("docker rm %s: %w: %s", name, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
)

// removeOrphanedDep removes a dependency container whose compose file is
// no longer on disk, but only when raioz created it for this dep under the
// same compose scope: a same-named container from another project or
// started by hand is never touched.
func removeOrphanedDep(ctx context.Context, svc interfaces.ServiceContext) error {
	owned, err := ownsDepContainer(ctx, svc)
	if err != nil {
		return err
	}
	if !owned {
		return nil
	}
	logging.InfoWithContext(ctx, "Compose file missing, removing dependency container directly",
		"name", svc.Name, "container", svc.ContainerName)
	return removeContainerFn(ctx, svc.ContainerName)
}

// ownsDepContainer reports whether svc.ContainerName carries the labels
// raioz stamps on this dependency. The compose scope covers both per-project
// and workspace-shared deps (ADR-050) without depending on com.raioz.project,
// which shared deps leave empty.
func ownsDepContainer(ctx context.Context, svc interfaces.ServiceContext) (bool, error) {
	want := map[string]string{
		naming.LabelManaged: "true",
		naming.LabelService: svc.Name,
		composeProjectLabel: DepComposeProjectNameFor(svc.ProjectName, svc.Name, svc.SharedDep),
	}
	for key, value := range want {
		got, err := containerLabelFn(ctx, svc.ContainerName, key)
		if err != nil {
			return false, fmt.Errorf("inspect %s: %w", svc.ContainerName, err)
		}
		if got != value {
			return false, nil
		}
	}
	return true, nil
}
