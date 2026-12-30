package upcase

import (
	"context"

	"raioz/internal/domain/interfaces"
	"raioz/internal/domain/models"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/output"
)

// RefreshProxyRoute points the proxy at where a service or dependency
// listens after being started again on its own: a rebuilt image or an
// edited config can move its port. hostPort is the port a host process was
// given; pass 0 for a container. A failure is a warning, since the service
// itself did start.
func RefreshProxyRoute(
	ctx context.Context, pm interfaces.ProxyManager, lookup naming.ContainerLookup,
	deps *models.Deps, projectDir, name string, hostPort int,
) {
	if pm == nil || !deps.Proxy || !shouldProxy(deps, name) {
		return
	}
	detections, _ := liveDetections(ctx, deps, projectDir)
	enrichDetectionsWithExposedPorts(ctx, deps, detections)
	det, ok := detections[name]
	if !ok {
		return
	}
	if !det.IsDocker() {
		if hostPort <= 0 && deps.Services[name].ProxyOverride == nil {
			return // nothing says the port moved
		}
		det.Port = hostPort
	}
	route := buildProxyRoute(ctx, lookup, deps, name, &det)

	pm.Configure(proxyConfigFor(deps))
	if err := pm.RetargetRoute(ctx, deps.Network.GetName(), name, route.Target, route.Port); err != nil {
		logging.WarnWithContext(ctx, "Failed to refresh proxy route",
			"service", name, "error", err.Error())
		output.PrintWarning(i18n.T("warning.proxy_route_refresh_failed", name))
	}
}
