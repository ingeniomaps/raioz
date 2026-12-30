package app

import (
	"context"
	"os/exec"

	"raioz/internal/config"
	"raioz/internal/domain/models"
	"raioz/internal/i18n"
	"raioz/internal/runtime"
)

// checkCaddy verifies that the image the proxy will run is available.
func (uc *DoctorUseCase) checkCaddy(ctx context.Context) DoctorCheck {
	image := proxyImageHere()
	if err := exec.CommandContext(ctx, runtime.Binary(), "image", "inspect", image).Run(); err != nil {
		return DoctorCheck{Name: "Caddy", Status: "warning", Message: i18n.T("doctor.caddy_missing", image)}
	}
	return DoctorCheck{Name: "Caddy", Status: "ok", Message: i18n.T("doctor.caddy_available", image)}
}

// proxyImageHere is the `proxy.image` of the project in the current folder,
// or the default: doctor also runs outside any project.
func proxyImageHere() string {
	if cfg, err := config.LoadYAML("raioz.yaml"); err == nil && cfg.Proxy != nil && cfg.Proxy.Image != "" {
		return cfg.Proxy.Image
	}
	return models.DefaultProxyImage
}

// checkMkcert verifies that mkcert is installed for local HTTPS.
// Inlines the binary lookup so this file does not import the proxy
// package (ADR-029) — proxy.HasMkcert remains as the canonical helper
// for callers already inside the proxy package.
func (uc *DoctorUseCase) checkMkcert(_ context.Context) DoctorCheck {
	if _, err := exec.LookPath("mkcert"); err != nil {
		return DoctorCheck{
			Name:    "mkcert",
			Status:  "warning",
			Message: "not installed (proxy will work without HTTPS). Install: https://github.com/FiloSottile/mkcert",
		}
	}
	return DoctorCheck{
		Name:    "mkcert",
		Status:  "ok",
		Message: i18n.T("doctor.mkcert_installed"),
	}
}

// checkRuntimes verifies common runtimes are available.
func (uc *DoctorUseCase) checkRuntimes(_ context.Context) DoctorCheck {
	runtimes := map[string]string{
		"node": "Node.js",
		"go":   "Go",
		"make": "Make",
	}

	var available []string
	for cmd, name := range runtimes {
		if _, err := exec.LookPath(cmd); err == nil {
			available = append(available, name)
		}
	}

	if len(available) == 0 {
		return DoctorCheck{
			Name:    "Runtimes",
			Status:  "warning",
			Message: "no host runtimes detected (node, go, make). Host services won't work.",
		}
	}

	msg := ""
	for i, r := range available {
		if i > 0 {
			msg += ", "
		}
		msg += r
	}

	return DoctorCheck{
		Name:    "Runtimes",
		Status:  "ok",
		Message: msg,
	}
}
