package upcase

import (
	"context"
	"strconv"
	"strings"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/naming"
)

// dockerfileContainerPort returns the port a Dockerfile service listens on
// inside its container, from the firmest evidence to the weakest: the port
// its Dockerfile exposes, what the user maps in `ports:`, what the image
// inherits from its base, and `port:`, which names the host side and is the
// container's too only when nothing is exposed — the same rule the runner
// publishes by. A guess from package.json comes last.
//
// The built image outranks the Dockerfile on disk: a file edited since the
// last build does not describe the container that is running.
func dockerfileContainerPort(
	ctx context.Context, project, name string, svc models.Service, det models.DetectResult,
) int {
	built, err := imagePickPortFn(ctx, naming.Container(project, name), det.ExposedPort)
	if err != nil {
		built = 0
	}
	if det.ExposedPort > 0 {
		if built > 0 {
			return built
		}
		return det.ExposedPort
	}
	for _, spec := range servicePorts(svc) {
		if _, container := splitPortSpec(spec); container > 0 {
			return container
		}
	}
	if built > 0 {
		return built
	}
	if svc.Port > 0 {
		return svc.Port
	}
	if det.Port > 0 {
		return det.Port
	}
	return inferServicePort(svc, det)
}

// applyDockerfileServicePort fills in how a Dockerfile service is reached:
// Port from another container, HostPort from the host. Without a published
// port there is no host address, so host callers must not be given one.
func applyDockerfileServicePort(
	ctx context.Context, ep *interfaces.ServiceEndpoint, project, name string,
	svc models.Service, det models.DetectResult,
) {
	ep.Port = dockerfileContainerPort(ctx, project, name, svc, det)
	ep.HostPort = 0
	if specs := servicePorts(svc); len(specs) > 0 {
		for _, spec := range specs {
			if host, container := splitPortSpec(spec); container == ep.Port && host > 0 {
				ep.HostPort = host
				break
			}
		}
	} else {
		ep.HostPort = svc.Port
	}
	ep.ContainerOnly = ep.HostPort == 0
}

// splitPortSpec reads a TCP `ports:` entry: `[ip:][host:]container[/tcp]`,
// taking the first port of a range. host is 0 when docker picks it.
func splitPortSpec(spec string) (host, container int) {
	spec, proto, _ := strings.Cut(strings.TrimSpace(spec), "/")
	if proto != "" && proto != "tcp" {
		return 0, 0
	}
	first := func(s string) int {
		s, _, _ = strings.Cut(s, "-")
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 {
			return 0
		}
		return n
	}
	parts := strings.Split(spec, ":")
	container = first(parts[len(parts)-1])
	if len(parts) > 1 {
		host = first(parts[len(parts)-2])
	}
	return host, container
}
