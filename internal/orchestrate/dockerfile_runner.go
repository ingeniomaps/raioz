package orchestrate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"raioz/internal/docker"
	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/runtime"
)

// register routes RuntimeDockerfile dispatches to DockerfileRunner.
func init() {
	register(models.RuntimeDockerfile, func(d *Dispatcher) runner { return d.dockerfile })
}

// DockerfileRunner handles services that have a Dockerfile but no compose file.
// It builds the image and runs it as a standalone container on the Raioz network.
type DockerfileRunner struct{}

// Start builds the Docker image and runs it. A container already running
// with the same configuration is reused, so a re-up rebuilds nothing; watch
// mode forces the rebuild by going through Restart, which removes the
// container first.
func (r *DockerfileRunner) Start(ctx context.Context, svc interfaces.ServiceContext) error {
	existing := r.inspectExisting(ctx, svc.ContainerName)
	if existing.reusable() && !mustReplace(ctx, svc) {
		logging.InfoWithContext(ctx, "Container already running, reusing",
			"container", svc.ContainerName)
		updateRunningLimits(ctx, svc.ContainerName, svc.Resources)
		return nil
	}

	// Named after the project as well as the service, so two projects with
	// a service called `api` do not build over each other's image tag.
	imageName := "raioz-" + svc.Name
	if svc.ProjectName != "" {
		imageName = naming.Container(svc.ProjectName, svc.Name)
	}

	logging.InfoWithContext(ctx, "Building Docker image",
		"service", svc.Name, "path", svc.Path, "image", imageName)

	// Build
	// The image carries the raioz labels too: every rebuild leaves the
	// previous one dangling, and `raioz clean --images` can only tell
	// those apart from the rest of the daemon's images by label.
	buildArgs := []string{"build", "-t", imageName, "-f", svc.Detection.Dockerfile}
	buildArgs = append(buildArgs, labelArgs(map[string]string{
		naming.LabelManaged: "true",
		naming.LabelProject: svc.ProjectName,
		naming.LabelService: svc.Name,
	})...)
	buildArgs = append(buildArgs, svc.Path)
	buildCmd := exec.CommandContext(ctx, runtime.Binary(), buildArgs...)
	buildCmd.Dir = svc.Path
	if output, err := buildCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker build failed: %w\n%s", err, string(output))
	}
	docker.ForgetImageExposedPort(imageName)

	// Only now: a build that fails leaves the running container serving.
	if err := r.clearExisting(ctx, svc, existing); err != nil {
		return err
	}

	// Prepare run args
	args := []string{"run", "-d",
		"--name", svc.ContainerName,
		"--network", svc.NetworkName,
		"--network-alias", svc.Name,
	}

	// ADR-001: down/status/the route GC find raioz containers by these
	// labels. Without them `down` reports success and leaves them running.
	args = append(args, labelArgs(withConfigLabel(naming.Labels(
		naming.WorkspaceName(), svc.ProjectName, svc.Name, naming.KindService,
	), svc))...)

	// Add host.docker.internal mapping (Linux without Docker Desktop).
	// Gated on runtime.Supports so nerdctl 1.x — which rejects the
	// host-gateway alias — doesn't crash. ADR-046.
	if runtime.Supports(runtime.HostGatewayAlias) {
		args = append(args, "--add-host=host.docker.internal:host-gateway")
	}

	args = append(args, resourceRunArgs(svc.Resources)...)

	// Add port mappings
	for _, port := range svc.Ports {
		args = append(args, "-p", port)
	}
	args = append(args, declaredPortArgs(ctx, svc, imageName)...)

	// Env files declared via `env:` in raioz.yaml. Emitted before the -e
	// flags so the discovery vars (which raioz computes) take precedence over
	// the file — the calculated host wins over a stale value in the file.
	for _, f := range svc.EnvFilePaths {
		args = append(args, "--env-file", f)
	}

	// Add env vars
	for k, v := range svc.EnvVars {
		args = append(args, "-e", k+"="+v)
	}

	args = append(args, imageName)

	logging.InfoWithContext(ctx, "Starting container",
		"service", svc.Name, "container", svc.ContainerName)

	runCmd := exec.CommandContext(ctx, runtime.Binary(), args...)
	if output, err := runCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker run failed: %w\n%s", err, string(output))
	}

	return nil
}

// labelArgs turns a label set into `--label k=v` flags, key-sorted so the
// command line is deterministic across runs (Go map iteration is not).
func labelArgs(labels map[string]string) []string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	args := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		args = append(args, "--label", k+"="+labels[k])
	}
	return args
}

// existingContainer is what already holds the service's container name.
// The zero value means nothing does.
type existingContainer struct {
	state   string
	managed bool
}

// reusable reports whether the container is up and raioz's. One without the
// labels predates ADR-001 and `down` can never stop it, so it is replaced.
func (c existingContainer) reusable() bool { return c.state == "running" && c.managed }

func (r *DockerfileRunner) inspectExisting(ctx context.Context, containerName string) existingContainer {
	if containerName == "" {
		return existingContainer{}
	}
	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect",
		"--format", "{{.State.Status}}|{{index .Config.Labels \""+naming.LabelManaged+"\"}}",
		containerName).Output()
	if err != nil {
		return existingContainer{} // container does not exist
	}
	state, managed, _ := strings.Cut(strings.TrimSpace(string(out)), "|")
	return existingContainer{state: state, managed: managed == "true"}
}

// clearExisting removes whatever holds our deterministic name, which would
// otherwise fail `docker run --name` with exit 125.
func (r *DockerfileRunner) clearExisting(
	ctx context.Context, svc interfaces.ServiceContext, existing existingContainer,
) error {
	if existing.state == "" {
		return nil
	}
	logging.InfoWithContext(ctx, "Removing previous container",
		"container", svc.ContainerName, "state", existing.state, "managed", existing.managed)
	if existing.reusable() {
		return r.Stop(ctx, svc)
	}
	rm := exec.CommandContext(ctx, runtime.Binary(), "rm", "-f", "-v", svc.ContainerName)
	if out, err := rm.CombinedOutput(); err != nil {
		return fmt.Errorf("docker rm %s: %w\n%s", svc.ContainerName, err, string(out))
	}
	return nil
}

// Stop stops and removes the container.
func (r *DockerfileRunner) Stop(ctx context.Context, svc interfaces.ServiceContext) error {
	// Best-effort: container may already be stopped or removed.
	stopCmd := exec.CommandContext(ctx, runtime.Binary(), "stop", svc.ContainerName)
	_ = stopCmd.Run()

	rmCmd := exec.CommandContext(ctx, runtime.Binary(), "rm", "-f", "-v", svc.ContainerName)
	_ = rmCmd.Run()

	return nil
}

// Restart stops and starts the container.
func (r *DockerfileRunner) Restart(ctx context.Context, svc interfaces.ServiceContext) error {
	if err := r.Stop(ctx, svc); err != nil {
		logging.WarnWithContext(ctx, "Failed to stop dockerfile service",
			"service", svc.Name, "error", err.Error())
	}
	return r.Start(ctx, svc)
}

// Status checks if the container is running.
func (r *DockerfileRunner) Status(ctx context.Context, svc interfaces.ServiceContext) (string, error) {
	cmd := exec.CommandContext(ctx, runtime.Binary(), "inspect",
		"--format", "{{.State.Status}}", svc.ContainerName)
	output, err := cmd.Output()
	if err != nil {
		return "stopped", nil
	}
	status := strings.TrimSpace(string(output))
	if status == "running" {
		return "running", nil
	}
	return "stopped", nil
}

// Logs shows container logs.
func (r *DockerfileRunner) Logs(ctx context.Context, svc interfaces.ServiceContext, follow bool, tail int) error {
	args := []string{"logs"}
	if follow {
		args = append(args, "-f")
	}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	args = append(args, svc.ContainerName)

	cmd := exec.CommandContext(ctx, runtime.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker logs: %w", err)
	}
	return nil
}
