package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"raioz/internal/domain/models"
	"raioz/internal/naming"
	"raioz/internal/netutil"
	"raioz/internal/runtime"
)

// PortInfo contains information about a port usage
type PortInfo struct {
	Port          string
	Project       string
	Service       string
	HostPort      int
	ContainerPort int
}

// CheckPortInUse is re-exported for backwards compatibility. Canonical
// home is netutil.CheckPortInUse — moved per ADR-029 so app/cli callers
// don't need to import the docker package for a pure stdlib probe.
var CheckPortInUse = netutil.CheckPortInUse

// ParsePort extracts host port from port string (format: "host:container")
func ParsePort(port string) (int, error) {
	parts := strings.Split(port, ":")
	if len(parts) == 0 || parts[0] == "" {
		return 0, fmt.Errorf("invalid port format: %s", port)
	}

	hostPort, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid port number: %s", parts[0])
	}

	return hostPort, nil
}

// GetAllActivePorts scans all workspace state files to find active ports
func GetAllActivePorts(baseDir string) ([]PortInfo, error) {
	var ports []PortInfo
	workspacesDir := filepath.Join(baseDir, "workspaces")

	// Read workspaces directory
	entries, err := os.ReadDir(workspacesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return ports, nil // No workspaces yet
		}
		return nil, fmt.Errorf("failed to read workspaces: %w", err)
	}

	// Check each workspace for state file
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		projectName := entry.Name()
		statePath := filepath.Join(workspacesDir, projectName, ".state.json")

		// Try to load state
		data, err := os.ReadFile(statePath)
		if err != nil {
			continue // Skip if can't read
		}

		// Parse JSON to extract ports
		var state struct {
			Project struct {
				Name string `json:"name"`
			} `json:"project"`
			Services map[string]struct {
				Docker struct {
					Ports []string `json:"ports"`
				} `json:"docker"`
			} `json:"services"`
			Infra map[string]struct {
				Ports []string `json:"ports"`
			} `json:"infra"`
		}

		if err := json.Unmarshal(data, &state); err != nil {
			continue // Skip if invalid JSON
		}

		// Extract ports from services
		for serviceName, svc := range state.Services {
			// Skip if no ports (host execution or no docker config)
			if len(svc.Docker.Ports) == 0 {
				continue
			}
			for _, port := range svc.Docker.Ports {
				hostPort, err := ParsePort(port)
				if err != nil {
					continue // Skip invalid ports
				}

				containerPort := hostPort
				parts := strings.Split(port, ":")
				if len(parts) == 2 {
					if cp, err := strconv.Atoi(parts[1]); err == nil {
						containerPort = cp
					}
				}

				ports = append(ports, PortInfo{
					Port:          port,
					Project:       projectName,
					Service:       serviceName,
					HostPort:      hostPort,
					ContainerPort: containerPort,
				})
			}
		}

		// Extract ports from infra
		for infraName, infra := range state.Infra {
			for _, port := range infra.Ports {
				hostPort, err := ParsePort(port)
				if err != nil {
					continue // Skip invalid ports
				}

				containerPort := hostPort
				parts := strings.Split(port, ":")
				if len(parts) == 2 {
					if cp, err := strconv.Atoi(parts[1]); err == nil {
						containerPort = cp
					}
				}

				ports = append(ports, PortInfo{
					Port:          port,
					Project:       projectName,
					Service:       infraName,
					HostPort:      hostPort,
					ContainerPort: containerPort,
				})
			}
		}
	}

	return ports, nil
}

// GetProjectUsingPort finds which project is using a specific host port
func GetProjectUsingPort(port string, baseDir string) (*PortInfo, error) {
	hostPort, err := ParsePort(port)
	if err != nil {
		return nil, err
	}

	activePorts, err := GetAllActivePorts(baseDir)
	if err != nil {
		return nil, err
	}

	// Find port in active ports
	for _, portInfo := range activePorts {
		if portInfo.HostPort == hostPort {
			return &portInfo, nil
		}
	}

	return nil, nil // Port not found
}

// FindAlternativePort suggests an alternative port if the requested one is in use
func FindAlternativePort(port string, maxAttempts int) (int, error) {
	hostPort, err := ParsePort(port)
	if err != nil {
		return 0, err
	}

	// Try nearby ports
	for offset := 1; offset <= maxAttempts; offset++ {
		// Try port + offset
		candidate := hostPort + offset
		inUse, err := CheckPortInUse(fmt.Sprintf("%d", candidate))
		if err != nil {
			continue
		}
		if !inUse {
			return candidate, nil
		}
	}

	return 0, fmt.Errorf("no available alternative port found near %d", hostPort)
}

// ValidatePorts checks if all ports in a project are available
func ValidatePorts(deps *models.Deps, baseDir string, projectName string) ([]PortConflict, error) {
	var conflicts []PortConflict
	var allPorts []string

	// Extract ports from services
	for _, svc := range deps.Services {
		// Skip if docker is nil (host execution - no docker ports)
		if svc.Docker == nil {
			continue
		}
		allPorts = append(allPorts, svc.Docker.Ports...)
	}

	// Extract ports from inline infra
	for _, entry := range deps.Infra {
		if entry.Inline != nil {
			allPorts = append(allPorts, entry.Inline.Ports...)
		}
	}

	// Check each port
	for _, port := range allPorts {
		// Check if port is in use
		inUse, err := CheckPortInUse(port)
		if err != nil {
			continue // Skip invalid ports
		}

		if inUse {
			// Check if it's used by another project
			portInfo, err := GetProjectUsingPort(port, baseDir)
			if err == nil && portInfo != nil && portInfo.Project != projectName {
				// Try to find alternative port
				altPort, err := FindAlternativePort(port, 10)
				altStr := ""
				if err == nil && altPort > 0 {
					altStr = fmt.Sprintf("%d", altPort)
				}

				conflicts = append(conflicts, PortConflict{
					Port:        port,
					Project:     portInfo.Project,
					Service:     portInfo.Service,
					Alternative: altStr,
				})
			}
		}
	}

	return conflicts, nil
}

// PortConflict represents a port conflict with another project
type PortConflict struct {
	Port        string
	Project     string
	Service     string
	Alternative string
}

// PortOccupant describes what is currently using a host port.
type PortOccupant struct {
	Port          int
	IsDocker      bool   // true when a Docker container holds the port
	ContainerName string // non-empty when IsDocker
	ContainerID   string // short ID when IsDocker
	IsRaioz       bool   // container name starts with the raioz prefix
	ProjectName   string // extracted from the container name if IsRaioz
	Workspace     string // com.raioz.workspace label, "" for per-project deps
	Service       string // com.raioz.service label (service/dep name)
}

// IdentifyPortOccupant checks what process or container is bound to a host
// port. When a Docker container publishes the port, the returned occupant
// carries its name/ID and whether it belongs to raioz.
func IdentifyPortOccupant(ctx context.Context, port int) PortOccupant {
	occ := PortOccupant{Port: port}

	cmd := exec.CommandContext(ctx, runtime.Binary(), "ps",
		"--filter", fmt.Sprintf("publish=%d", port),
		"--format", "{{.Names}}\t{{.ID}}")
	out, err := cmd.Output()
	if err != nil {
		out = containerPublishing(ctx, port) // podman has no publish filter
	}
	if strings.TrimSpace(string(out)) == "" {
		return occ // not a Docker container (or docker not reachable)
	}

	line := strings.TrimSpace(strings.Split(string(out), "\n")[0])
	parts := strings.SplitN(line, "\t", 2)
	if len(parts) < 1 || parts[0] == "" {
		return occ
	}

	occ.IsDocker = true
	occ.ContainerName = parts[0]
	if len(parts) == 2 {
		occ.ContainerID = parts[1]
	}

	// Primary check: raioz labels. These are stamped on every container
	// raioz creates (services, deps, proxy) regardless of how the container
	// got named — including deps brought up via user-supplied compose files
	// where `container_name:` is dictated by the user, not by raioz naming
	// rules. See.
	if managed, _ := GetContainerLabel(ctx, occ.ContainerName, naming.LabelManaged); managed == "true" {
		occ.IsRaioz = true
		if proj, _ := GetContainerLabel(ctx, occ.ContainerName, naming.LabelProject); proj != "" {
			occ.ProjectName = proj
		}
		// Workspace-shared deps omit the project label (ADR-002), so the
		// caller distinguishes "my own shared dep" from a foreign container
		// by matching workspace + service instead of project.
		occ.Workspace, _ = GetContainerLabel(ctx, occ.ContainerName, naming.LabelWorkspace)
		occ.Service, _ = GetContainerLabel(ctx, occ.ContainerName, naming.LabelService)
		return occ
	}

	// Fallback: legacy name-prefix heuristic. Covers containers created
	// before labels were introduced (pre-label baseline) so we don't
	// regress users with stale containers on disk.
	pfx := naming.GetPrefix() + "-"
	if strings.HasPrefix(occ.ContainerName, pfx) {
		occ.IsRaioz = true
		// Container name format: {prefix}-{project}-{service}
		// Extract project name (second segment).
		rest := strings.TrimPrefix(occ.ContainerName, pfx)
		if idx := strings.Index(rest, "-"); idx > 0 {
			occ.ProjectName = rest[:idx]
		}
	}

	return occ
}

// containerPublishing finds the container publishing a host port by reading
// every running container's ports, as "name\tid"; empty when there is none.
func containerPublishing(ctx context.Context, port int) []byte {
	out, err := exec.CommandContext(ctx, runtime.Binary(), "ps",
		"--format", "{{.Names}}\t{{.ID}}\t{{.Ports}}").Output()
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) == 3 && slices.Contains(parsePublishedHostPorts(f[2]), port) {
			return []byte(f[0] + "\t" + f[1])
		}
	}
	return nil
}

// FormatPortConflicts formats port conflicts for display
func FormatPortConflicts(conflicts []PortConflict) string {
	if len(conflicts) == 0 {
		return ""
	}

	var lines []string
	for _, conflict := range conflicts {
		line := fmt.Sprintf(
			"  Port %s is used by project '%s', service '%s'",
			conflict.Port, conflict.Project, conflict.Service,
		)
		if conflict.Alternative != "" {
			line += fmt.Sprintf(" (suggested alternative: %s)", conflict.Alternative)
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}
