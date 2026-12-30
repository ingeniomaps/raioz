package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"

	"raioz/internal/logging"
	"raioz/internal/runtime"
)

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

// syncNetworkAliases gives the running proxy the hostnames it lacks on the
// network. Docker sets aliases only when a container joins, so it leaves and
// joins again: a cut under a second, against several for a new container.
//
// An error means the proxy is off the network and has to be recreated.
func (m *Manager) syncNetworkAliases(ctx context.Context, containerName string) error {
	release, err := m.acquireWorkspaceLock()
	if err != nil {
		logging.WarnWithContext(ctx, "Proxy aliases not checked", "error", err.Error())
		return nil
	}
	defer release()

	out, err := exec.CommandContext(ctx, runtime.Binary(), "inspect", "--format",
		"{{json .NetworkSettings.Networks}}", containerName).Output()
	var networks map[string]proxyNetwork
	if err != nil || json.Unmarshal(out, &networks) != nil {
		logging.WarnWithContext(ctx, "Proxy aliases could not be read", "container", containerName)
		return nil
	}
	current, attached := networks[m.networkName]
	wanted := m.networkAliases()
	if attached && !slices.ContainsFunc(wanted, func(h string) bool {
		return !slices.Contains(current.Aliases, h)
	}) {
		return nil
	}

	logging.InfoWithContext(ctx, "Reconnecting proxy to add hostnames",
		"container", containerName, "network", m.networkName)
	if attached {
		out, err := exec.CommandContext(ctx, runtime.Binary(),
			"network", "disconnect", m.networkName, containerName).CombinedOutput()
		if err != nil {
			logging.WarnWithContext(ctx, "Proxy kept its old hostnames",
				"error", err.Error(), "output", string(out))
			return nil
		}
	}

	args := []string{"network", "connect"}
	ip := current.pinnedIP()
	if ip != "" {
		args = append(args, "--ip", ip)
	}
	for _, h := range wanted {
		args = append(args, "--alias", h)
	}
	args = append(args, m.networkName, containerName)
	// Finish what the disconnect began even if the user cancels: the proxy
	// serves the whole workspace.
	connect := exec.CommandContext(context.WithoutCancel(ctx), runtime.Binary(), args...)
	if out, err := connect.CombinedOutput(); err != nil {
		m.keptIP = ip
		return fmt.Errorf("failed to reconnect proxy to %s: %w\n%s", m.networkName, err, string(out))
	}
	m.waitUntilListening(ctx, ip)
	return nil
}
