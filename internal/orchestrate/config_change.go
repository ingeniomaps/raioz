package orchestrate

import (
	"context"
	"os/exec"
	"slices"
	"strings"

	"raioz/internal/docker"
	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/fingerprint"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/output"
	"raioz/internal/runtime"
)

// withConfigLabel adds the configuration a container is created with to its
// labels, which is where the next `up` reads it back (ADR-052).
func withConfigLabel(labels map[string]string, svc interfaces.ServiceContext) map[string]string {
	if svc.ConfigFingerprint != "" {
		labels[naming.LabelConfig] = svc.ConfigFingerprint
	}
	return labels
}

// mustReplace reports whether a running container no longer matches what the
// context asks for and can be replaced. A shared dependency that another
// project is using is reported and left alone.
func mustReplace(ctx context.Context, svc interfaces.ServiceContext) bool {
	if svc.ConfigFingerprint == "" || !configChanged(ctx, svc) {
		return false
	}
	if len(svc.SharedWith) > 0 {
		output.PrintWarning(i18n.T("up.shared_config_changed",
			svc.Name, strings.Join(svc.SharedWith, ", "), svc.Name))
		return false
	}
	if svc.SharedDep && !mountsSameVolumes(ctx, svc) {
		output.PrintWarning(i18n.T("up.shared_volume_differs", svc.Name, svc.Name))
		return false
	}
	output.PrintInfo(i18n.T("up.config_changed", svc.Name))
	return true
}

func configChanged(ctx context.Context, svc interfaces.ServiceContext) bool {
	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect", "--format",
		`{{index .Config.Labels "`+naming.LabelConfig+`"}}|{{.HostConfig.Memory}}|{{.HostConfig.NanoCpus}}`,
		svc.ContainerName).Output()
	if err != nil {
		return false
	}
	fields := strings.Split(strings.TrimSpace(string(out)), "|")
	if len(fields) != 3 || fields[0] == "" {
		return false
	}
	if fingerprint.Changed(fields[0], svc.ConfigFingerprint) {
		return true
	}
	// `docker update` adds and moves a cap but cannot take one away. In a
	// compose dependency the cap may be the file's own.
	if len(svc.ExternalComposeFiles) > 0 {
		return false
	}
	res := svc.Resources
	noMemory := res.IsZero() || res.Memory == ""
	noCPUs := res.IsZero() || res.CPUs <= 0
	return (noMemory && isSet(fields[1])) || (noCPUs && isSet(fields[2]))
}

func isSet(limit string) bool { return limit != "" && limit != "0" && limit != "<no value>" }

// mountsSameVolumes reports whether the named volumes the container would be
// recreated with are the ones it has. Their names carry the project, so a
// shared dependency started by another one keeps its data elsewhere, and
// recreating it from here would bring it back empty.
func mountsSameVolumes(ctx context.Context, svc interfaces.ServiceContext) bool {
	wanted, err := applyDepVolumes(svc, map[string]any{})
	if err != nil || len(wanted) == 0 {
		return err == nil
	}
	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect", "--format",
		"{{range .Mounts}}{{.Name}} {{end}}", svc.ContainerName).Output()
	if err != nil {
		return false
	}
	mounted := strings.Fields(string(out))
	// Compose puts its project name in front of the volume's.
	scope := DepComposeProjectNameFor(svc.ProjectName, svc.Name, svc.SharedDep)
	for _, volume := range wanted {
		if !slices.Contains(mounted, scope+"_"+volume) {
			return false
		}
	}
	return true
}

// dropReplacedContainers removes the containers a service left under another
// runtime: one that moved from a Dockerfile to a host command would
// otherwise keep running twice.
func dropReplacedContainers(ctx context.Context, svc interfaces.ServiceContext) {
	if svc.Detection.Runtime == models.RuntimeImage || svc.ProjectName == "" || svc.ConfigFingerprint == "" {
		return
	}
	for _, name := range docker.ListContainersByLabels(ctx, map[string]string{
		naming.LabelManaged: "true",
		naming.LabelProject: svc.ProjectName,
		naming.LabelService: svc.Name,
		naming.LabelKind:    naming.KindService,
	}) {
		scope, err := containerLabelFn(ctx, name, composeProjectLabel)
		if err != nil {
			continue
		}
		fromCompose := scope != ""
		switch {
		case svc.Detection.Runtime == models.RuntimeCompose && fromCompose,
			svc.Detection.Runtime == models.RuntimeDockerfile && !fromCompose:
			continue
		}
		logging.InfoWithContext(ctx, "Removing container of the service's previous runtime",
			"service", svc.Name, "container", name)
		if err := removeContainerFn(ctx, name); err != nil {
			logging.WarnWithContext(ctx, "Could not remove the previous container",
				"container", name, "error", err.Error())
		}
	}
}
