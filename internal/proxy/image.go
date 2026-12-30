package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"raioz/internal/domain/models"
	"raioz/internal/logging"
	"raioz/internal/runtime"
)

// siblingProjects returns what every other project of the workspace has
// persisted. Empty when the proxy is not shared.
func (m *Manager) siblingProjects() []persistedProject {
	var out []persistedProject
	for _, pp := range m.loadAllProjectRoutes() {
		if pp.Project != m.projectName {
			out = append(out, pp)
		}
	}
	return out
}

// wantedImage is the image the proxy must run: the one this project
// declares, else the one a sibling declares, else the default.
func (m *Manager) wantedImage() string {
	if m.image != "" {
		return m.image
	}
	for _, pp := range m.siblingProjects() {
		if pp.Image != "" {
			return pp.Image
		}
	}
	return models.DefaultProxyImage
}

// ImageConflict returns the sibling, and its image, that the running shared
// proxy cannot satisfy together with this project's `proxy.image`. Empty
// when there is no conflict.
func (m *Manager) ImageConflict(ctx context.Context) (project, image string) {
	if m.image == "" || !m.isWorkspaceShared() {
		return "", ""
	}
	for _, pp := range m.siblingProjects() {
		if pp.Image == "" || sameImage(pp.Image, m.image) {
			continue
		}
		// A route file can outlive its project; without a proxy it binds nobody.
		if running, _ := m.isRunning(ctx, m.containerName()); !running {
			return "", ""
		}
		return pp.Project, pp.Image
	}
	return "", ""
}

// sameImage compares two references. Podman records the full name of what
// was asked for in short form.
func sameImage(a, b string) bool {
	return fullImageName(a) == fullImageName(b)
}

func fullImageName(ref string) string {
	ref = strings.TrimPrefix(ref, "docker.io/")
	ref = strings.TrimPrefix(ref, "library/")
	if !strings.ContainsAny(ref[strings.LastIndex(ref, "/")+1:], ":@") {
		ref += ":latest"
	}
	return ref
}

// runsOtherImage reports whether the running proxy was created from an image
// other than the wanted one. Unknown counts as no: it is not worth an outage.
func (m *Manager) runsOtherImage(ctx context.Context, containerName, wanted string) bool {
	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect",
		"--format", "{{.Config.Image}}", containerName).Output()
	current := strings.TrimSpace(string(out))
	return err == nil && current != "" && !sameImage(current, wanted)
}

// ensureImage pulls the image unless it is already here. It runs before a
// live proxy is removed, so a bad tag or no network leaves that one serving.
func ensureImage(ctx context.Context, image string) error {
	if exec.CommandContext(ctx, runtime.Binary(), "image", "inspect", image).Run() == nil {
		return nil
	}
	logging.InfoWithContext(ctx, "Pulling proxy image", "image", image)
	if out, err := exec.CommandContext(ctx, runtime.Binary(), "pull", image).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to pull proxy image %s: %w\n%s", image, err, string(out))
	}
	return nil
}

// fetchImage is ensureImage for the image about to run. When the one this
// project declares cannot be had, it stops being on record, or siblings that
// declare none would inherit it.
func (m *Manager) fetchImage(ctx context.Context, image string) error {
	err := ensureImage(ctx, image)
	if err != nil && m.image != "" {
		m.image = ""
		if saveErr := m.SaveProjectRoutes(); saveErr != nil {
			logging.WarnWithContext(ctx, "Could not drop the proxy image from the route file",
				"error", saveErr.Error())
		}
	}
	return err
}

// proxyHostConfig is the part of `docker inspect` that keepSharedSettings reads.
type proxyHostConfig struct {
	PortBindings map[string][]struct{ HostIp string } //nolint:revive // Docker's own field name
	Memory       int64
	NanoCpus     int64
}

type proxyNetwork struct {
	IPAMConfig *struct{ IPv4Address string }
}

// keepSharedSettings carries the running proxy's host binding, pinned IP and
// cap over to its replacement when siblings use it: replacing the container
// must not change how they reach it. Call before removing the container.
func (m *Manager) keepSharedSettings(ctx context.Context, containerName string) {
	if len(m.siblingProjects()) == 0 {
		return
	}
	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect", "--format",
		"{{json .HostConfig}}\n{{json .NetworkSettings.Networks}}", containerName).Output()
	if err != nil {
		return
	}
	var host proxyHostConfig
	var networks map[string]proxyNetwork
	dec := json.NewDecoder(strings.NewReader(string(out)))
	if dec.Decode(&host) != nil || dec.Decode(&networks) != nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	bindings := host.PortBindings["443/tcp"]
	m.publish = len(bindings) > 0
	if m.publish {
		m.bindHost = bindings[0].HostIp
	}
	if n := networks[m.networkName]; n.IPAMConfig != nil {
		m.keptIP = n.IPAMConfig.IPv4Address
	}
	if m.resources.IsZero() && (host.Memory > 0 || host.NanoCpus > 0) {
		m.resources = &models.Resources{CPUs: float64(host.NanoCpus) / 1e9}
		if host.Memory > 0 {
			m.resources.Memory = strconv.FormatInt(host.Memory, 10)
		}
	}
}

// networkAliases returns every hostname the proxy answers for, siblings
// included, so containers keep resolving them after a recreate.
func (m *Manager) networkAliases() []string {
	seen := make(map[string]bool)
	var out []string
	add := func(hosts []string) {
		for _, h := range hosts {
			if h != "" && !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	for _, r := range sortedRoutes(m.snapshotRoutes()) {
		add(routeHostnames(r, m.domain))
	}
	for _, pp := range m.siblingProjects() {
		for _, r := range pp.Routes {
			add(routeHostnames(r, pp.Domain))
		}
	}
	return out
}
