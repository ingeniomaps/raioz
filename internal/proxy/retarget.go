package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"raioz/internal/domain/interfaces"
	"raioz/internal/fsutil"
	"raioz/internal/logging"
	"raioz/internal/naming"
)

// projectRoutesFile sits next to a per-project Caddyfile and goes away with
// its directory on down. The shared proxy keeps its own under routes/.
const projectRoutesFile = "routes.json"

// RetargetRoute points a route the proxy already serves at a new upstream
// and reloads. Everything else in the project's routes stays as `up` left
// it, so a partial `up --only` is not widened. A service without a served
// route, or whose upstream did not change, is left alone.
func (m *Manager) RetargetRoute(
	ctx context.Context, networkName, service, target string, port int,
) error {
	m.networkName = networkName
	changed, err := m.retargetPersisted(service, target, port)
	if err != nil || !changed {
		return err
	}
	if running, _ := m.isRunning(ctx, m.containerName()); !running {
		return nil // the next start renders the updated file
	}
	return m.Reload(ctx)
}

// retargetPersisted updates the route on disk and loads the project's
// routes into memory, which is what a per-project Caddyfile renders from.
func (m *Manager) retargetPersisted(service, target string, port int) (bool, error) {
	release, err := m.acquireWorkspaceLock()
	if err != nil {
		return false, err
	}
	defer release()

	path := m.ownRoutesPath(m.networkName)
	pp, err := readPersistedProject(path)
	if err != nil {
		return false, err
	}

	changed := false
	for i := range pp.Routes {
		r := &pp.Routes[i]
		if r.ServiceName == service && (r.Target != target || r.Port != port) {
			r.Target, r.Port = target, port
			changed = true
		}
	}
	if !changed {
		return false, nil
	}
	if err := writePersistedProject(path, pp); err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range pp.Routes {
		m.routes[r.ServiceName] = r
	}
	return true, nil
}

// PersistedRoutes returns the routes this project's last `up` wrote.
func (m *Manager) PersistedRoutes(networkName string) []interfaces.ProxyRoute {
	pp, err := readPersistedProject(m.ownRoutesPath(networkName))
	if err != nil {
		logging.Warn("failed to read the project's proxy routes", "error", err.Error())
	}
	return pp.Routes
}

func (m *Manager) ownRoutesPath(networkName string) string {
	if m.isWorkspaceShared() {
		return m.projectRoutesPath()
	}
	return filepath.Join(naming.ProxyDir(networkName), projectRoutesFile)
}

// readPersistedProject returns an empty project when the file is missing.
func readPersistedProject(path string) (persistedProject, error) {
	var pp persistedProject
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return pp, nil
	}
	if err != nil {
		return pp, fmt.Errorf("failed to read routes file: %w", err)
	}
	if err := json.Unmarshal(data, &pp); err != nil {
		return persistedProject{}, fmt.Errorf("failed to parse routes file: %w", err)
	}
	return pp, nil
}

// saveOwnRoutes records the routes a per-project Caddyfile was rendered
// from, for a later RetargetRoute or partial `up`. Best effort.
func (m *Manager) saveOwnRoutes(dir string, routes []interfaces.ProxyRoute) {
	pp := persistedProject{
		Project: m.projectName, Domain: m.domain, TLSMode: m.tlsMode,
		Routes: routes, ProjectDir: m.projectDir,
	}
	if err := writePersistedProject(filepath.Join(dir, projectRoutesFile), pp); err != nil {
		logging.Warn("failed to save the project's proxy routes", "error", err.Error())
	}
}

func writePersistedProject(path string, pp persistedProject) error {
	data, err := json.MarshalIndent(pp, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal routes: %w", err)
	}
	if err := fsutil.WriteFileAtomic(path, data, 0o600); err != nil {
		return fmt.Errorf("failed to write routes file: %w", err)
	}
	return nil
}
