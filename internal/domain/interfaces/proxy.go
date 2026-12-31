package interfaces

import (
	"context"

	"raioz/internal/domain/models"
)

// ProxyRoute defines how traffic reaches a service through the proxy.
type ProxyRoute struct {
	ServiceName string
	Hostname    string // e.g., "api" → "api.localhost"
	// Aliases lists extra subdomains that must resolve to the same
	// upstream. Each alias becomes a sibling hostname in the Caddy site
	// block and an additional Docker `--network-alias` so containers can
	// reach the service by any of them. Empty means "no aliases".
	Aliases   []string
	Target    string // e.g., "api:3000" (container) or "host.docker.internal:3001" (host)
	Port      int
	WebSocket bool
	Stream    bool
	GRPC      bool
}

// ProxyConfig captures every option that used to be applied to a
// ProxyManager through individual setters (SetDomain, SetTLSMode,
// SetPublish, …). Building the value once and passing it to Configure
// replaces the "remember to call all eight setters" orchestration that
// pre-dated ADR-013.
//
// Zero-value ProxyConfig is valid: it means "defaults" (localhost
// domain, mkcert TLS, host publish enabled). Each field's zero-value
// semantics are documented inline.
type ProxyConfig struct {
	Domain        string  // empty → "localhost"
	TLSMode       TLSMode // empty → TLSModeLocal — vendor-neutral, see tls_mode.go
	BindHost      string  // empty → manager default (127.0.0.1)
	ProjectName   string  // empty → no project scope (one-shot CLI ops)
	Workspace     string  // non-empty → workspace-shared mode
	NetworkSubnet string  // CIDR; empty → Docker auto-assigns
	ContainerIP   string  // empty + NetworkSubnet → derive <base>.1.1
	Image         string  // empty → a sibling's, else models.DefaultProxyImage
	Publish       *bool   // nil → default (true); *false → no host binding
	// Resources caps the proxy container's memory and CPU; nil → no cap.
	Resources  *models.Resources
	ProjectDir string // abs path to the project dir; persisted into the
	// route file so the down flow's orphan GC can probe the project's
	// host-side liveness (ADR-005). Empty → liveness unknown, never pruned.
}

// ProxyManager defines operations for managing the reverse proxy.
// ADR-013 + ADR-032: the 8 per-field setters that used to live here
// were removed; configuration goes exclusively through Configure.
type ProxyManager interface {
	// Configure applies a ProxyConfig to the manager in one call.
	// Canonical entry point for configuration (ADR-013 Phase 2).
	Configure(cfg ProxyConfig)
	// BusyHostPorts returns the host ports the proxy needs and something
	// else holds. Empty when the proxy does not publish or already runs.
	// Call after Configure.
	BusyHostPorts(ctx context.Context) []int
	// ImageConflict returns the workspace sibling, and its image, that the
	// running proxy cannot satisfy together with this project's. Empty when
	// there is none. Call after Configure.
	ImageConflict(ctx context.Context) (project, image string)
	// Start starts the proxy container on the given network.
	Start(ctx context.Context, networkName string) error
	// Stop stops the proxy container.
	Stop(ctx context.Context) error
	// AddRoute adds or updates a route for a service.
	AddRoute(ctx context.Context, route ProxyRoute) error
	// RemoveRoute removes a route for a service.
	RemoveRoute(ctx context.Context, serviceName string) error
	// RetargetRoute points a route already being served at a new upstream
	// and reloads, leaving every other route as `up` wrote it. A no-op when
	// the service has no route or nothing changed. Call after Configure.
	RetargetRoute(ctx context.Context, networkName, service, target string, port int) error
	// PersistedRoutes returns the routes this project's last `up` wrote,
	// nil when there are none. Call after Configure.
	PersistedRoutes(networkName string) []ProxyRoute
	// GetURL returns the HTTPS URL for a service (e.g., "https://api.localhost").
	GetURL(serviceName string) string
	// Reload regenerates the proxy config and applies it without downtime.
	Reload(ctx context.Context) error
	// Status returns whether the proxy is running.
	Status(ctx context.Context) (bool, error)
	// SaveProjectRoutes persists this project's currently-known routes to
	// the workspace's shared routes directory so the next Caddyfile
	// generation includes them. No-op in per-project mode.
	SaveProjectRoutes() error
	// RemoveProjectRoutes deletes this project's persisted routes file.
	// Idempotent. No-op in per-project mode.
	RemoveProjectRoutes() error
	// RemainingProjects returns the number of persisted project routes
	// files still in the workspace. Used by the down flow to decide
	// between Reload (siblings remain) and Stop (last one out).
	RemainingProjects() int
	// ListProjectsWithRoutes returns the name of every project that has a
	// persisted routes file in the workspace. The down flow crosses this
	// against live containers to detect orphan files (ADR-005).
	ListProjectsWithRoutes() []string
	// RemoveRoutesFor deletes the persisted routes file for an arbitrary
	// project in the workspace (not necessarily the manager's own). Used by
	// the down flow's orphan-route GC. Idempotent.
	RemoveRoutesFor(project string) error
	// ProjectDirFor returns the project directory persisted in the given
	// project's routes file, or "" when the file is missing, unreadable, or
	// predates the field. The orphan-route GC uses it to probe host-side
	// liveness before pruning; "" means unknown → never prune (ADR-005).
	ProjectDirFor(project string) string
	// RouteTargetsFor returns the container-name targets persisted in the
	// given project's routes file (host-gateway targets excluded). A running
	// one is proof of life for a launcher-pattern project (ADR-005).
	RouteTargetsFor(project string) []string
	// IsPublished reports the current publish flag (true when host ports
	// are bound).
	IsPublished() bool
	// HostsLine returns an /etc/hosts-style line mapping the proxy's
	// container IP to every route hostname. Returns "" when the IP
	// can't be resolved or there are no routes.
	HostsLine() string
}
