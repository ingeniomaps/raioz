package proxy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"raioz/internal/domain/interfaces"
	"raioz/internal/naming"
)

// tlsConfig holds TLS generation parameters.
type tlsConfig struct {
	mode     string // "mkcert", "letsencrypt", or ""
	certsDir string
	domain   string
}

// generateCaddyfile creates a Caddyfile from the current routes and writes it to a temp file.
//
// In workspace-shared mode the Caddyfile is the union of every project's
// persisted route file (see SaveProjectRoutes / loadAllProjectRoutes), so
// project A keeps HTTPS routing while project B independently `up`s its own
// routes. In per-project mode it falls back to the manager's in-memory
// route map — preserving the legacy behavior for projects without a
// workspace declaration.
func (m *Manager) generateCaddyfile() (string, error) {
	var b strings.Builder

	// Pick the global TLS mode. In shared mode the union of projects may
	// contain mixed TLS modes; we err on the safe side and emit
	// `auto_https disable_certs` if ANY contributor is using mkcert
	// (otherwise Caddy would try ACME for those routes and hang on custom
	// domains without public DNS).
	globalTLS := m.tlsMode
	if m.isWorkspaceShared() {
		for _, pp := range m.loadAllProjectRoutes() {
			if pp.TLSMode == "mkcert" {
				globalTLS = "mkcert"
				break
			}
		}
	}

	b.WriteString("{\n")
	switch globalTLS {
	case "mkcert":
		// disable_certs (not off): stops ACME so Caddy never hangs on
		// custom domains without public DNS (the ADR-004
		// protection), while KEEPING the HTTP→HTTPS redirect. `off`
		// killed the redirect too, so http://<svc> just dead-ended. The
		// mkcert cert is still loaded via the per-site `tls /certs/...`
		// directive — loaded certs aren't "automatic", so disable_certs
		// leaves them alone.
		b.WriteString("\tauto_https disable_certs\n")
	case "letsencrypt":
		// Real TLS: let Caddy handle ACME as usual.
	}
	b.WriteString("}\n\n")

	if m.isWorkspaceShared() {
		// Render every project's routes with that project's own domain
		// and tls mode — siblings can run on different subdomains, even
		// different domains, without overwriting each other's site blocks.
		for _, pp := range m.loadAllProjectRoutes() {
			tls := tlsConfig{
				mode:     pp.TLSMode,
				certsDir: m.certsDir,
				domain:   pp.Domain,
			}
			// Sort within a project too; loadAllProjectRoutes already
			// sorts the outer slice.
			perProject := make(map[string]interfaces.ProxyRoute, len(pp.Routes))
			for _, r := range pp.Routes {
				perProject[r.ServiceName] = r
			}
			for _, route := range sortedRoutes(perProject) {
				writeRouteBlock(&b, route, pp.Domain, tls)
				b.WriteString("\n")
			}
		}
	} else {
		tls := tlsConfig{mode: m.tlsMode, certsDir: m.certsDir, domain: m.domain}
		// snapshotRoutes copies under RLock so concurrent AddRoute
		// from a watcher goroutine doesn't race (ADR-028); sortedRoutes
		// pins the order.
		for _, route := range sortedRoutes(m.snapshotRoutes()) {
			writeRouteBlock(&b, route, m.domain, tls)
			b.WriteString("\n")
		}
	}

	writeFallbackBlock(&b, globalTLS, m.certsDir)

	// Workspace-shared mode keeps the Caddyfile in a workspace-scoped
	// directory (/tmp/<workspace>/proxy/) so all projects in the workspace
	// see the same canonical file.
	var dir string
	if m.isWorkspaceShared() {
		dir = naming.WorkspaceProxyDir()
	} else {
		dir = naming.ProxyDir(m.networkName)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create proxy config dir: %w", err)
	}

	path := filepath.Join(dir, "Caddyfile")
	if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write Caddyfile: %w", err)
	}
	if !m.isWorkspaceShared() {
		m.saveOwnRoutes(dir, sortedRoutes(m.snapshotRoutes()))
	}

	return path, nil
}

// writeRouteBlock writes a single Caddy site block for a service route.
// Emits a comma-separated address list when route.Aliases is non-empty so
// multiple hostnames share one upstream — same semantics as declaring two
// services pointing to the same container, but without duplicating the
// reverse_proxy block.
func writeRouteBlock(b *strings.Builder, route interfaces.ProxyRoute, domain string, tls tlsConfig) {
	hostnames := routeHostnames(route, domain)

	switch tls.mode {
	case "letsencrypt":
		// Real domain with automatic Let's Encrypt — Caddy fetches a cert
		// per hostname listed in the address line.
		fmt.Fprintf(b, "%s {\n", joinAddrs(hostnames, "https://"))
	case "mkcert":
		if tls.certsDir != "" {
			fmt.Fprintf(b, "%s {\n", joinAddrs(hostnames, "https://"))
			fmt.Fprintf(b, "\ttls /certs/%s /certs/%s\n", certFileName, keyFileName)
		} else {
			fmt.Fprintf(b, "%s {\n", joinAddrs(hostnames, "http://"))
		}
	default:
		fmt.Fprintf(b, "%s {\n", joinAddrs(hostnames, "http://"))
	}

	// reverse_proxy directive with appropriate options
	target := route.Target
	if route.Port > 0 && !strings.Contains(target, ":") {
		target = fmt.Sprintf("%s:%d", target, route.Port)
	}

	if route.GRPC {
		fmt.Fprintf(b, "\treverse_proxy h2c://%s\n", target)
	} else if route.Stream {
		fmt.Fprintf(b, "\treverse_proxy %s {\n", target)
		b.WriteString("\t\tflush_interval -1\n")
		b.WriteString("\t}\n")
	} else if route.WebSocket {
		fmt.Fprintf(b, "\treverse_proxy %s {\n", target)
		b.WriteString("\t\theader_up X-Forwarded-Proto {scheme}\n")
		b.WriteString("\t}\n")
	} else {
		fmt.Fprintf(b, "\treverse_proxy %s\n", target)
	}

	b.WriteString("}\n")
}

// writeFallbackBlock adds the catch-all site that answers 404 for a
// hostname no route claims. Without it Caddy serves an empty 200 there,
// which reads as "the service is up and returns nothing" instead of "that
// name is not routed".
//
// Only the scheme the routes are served on gets one: Caddy's own
// HTTP→HTTPS redirects keep owning port 80 in mkcert mode. ACME mode gets
// none — a catch-all there has no certificate to present.
func writeFallbackBlock(b *strings.Builder, tlsMode, certsDir string) {
	switch {
	case tlsMode == "letsencrypt":
		return
	case tlsMode == "mkcert" && certsDir != "":
		b.WriteString("https:// {\n")
		fmt.Fprintf(b, "\ttls /certs/%s /certs/%s\n", certFileName, keyFileName)
	default:
		b.WriteString("http:// {\n")
	}
	b.WriteString("\trespond \"raioz: no route for {host}\" 404\n")
	b.WriteString("}\n")
}

// GenerateCaddyfileContent returns the Caddyfile content as a string (for testing).
func (m *Manager) GenerateCaddyfileContent() string {
	var b strings.Builder
	tls := tlsConfig{mode: m.tlsMode, certsDir: m.certsDir, domain: m.domain}
	for _, route := range sortedRoutes(m.snapshotRoutes()) {
		writeRouteBlock(&b, route, m.domain, tls)
		b.WriteString("\n")
	}
	return b.String()
}

// routeHostnames returns the primary + alias hostnames expanded under the
// given domain. Primary first so the order in the Caddyfile matches the
// order the user declared in raioz.yaml — helps when reading generated
// config and when Caddy logs the first hostname as the "canonical" one.
func routeHostnames(route interfaces.ProxyRoute, domain string) []string {
	out := make([]string, 0, 1+len(route.Aliases))
	out = append(out, route.Hostname+"."+domain)
	for _, alias := range route.Aliases {
		if alias == "" {
			continue
		}
		out = append(out, alias+"."+domain)
	}
	return out
}

// joinAddrs prefixes each hostname with scheme ("http://" or "https://")
// and joins them with ", " so a site block can front multiple addresses:
//
//	https://sso.example.dev, https://accounts.example.dev {
//	    ...
//	}
//
// Caddy accepts this form natively — it expands to one virtual host per
// address sharing the same route directives.
func joinAddrs(hostnames []string, scheme string) string {
	parts := make([]string, len(hostnames))
	for i, h := range hostnames {
		parts[i] = scheme + h
	}
	return strings.Join(parts, ", ")
}
