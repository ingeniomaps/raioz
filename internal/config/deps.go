package config

import (
	"raioz/internal/domain/models"
	raiozerrors "raioz/internal/errors"
	"raioz/internal/i18n"
)

// Type aliases keep `config.Foo` callers compiling while the canonical
// definitions live in internal/domain/models (see ADR-009).
type (
	Deps                = models.Deps
	Project             = models.Project
	ProjectCommands     = models.ProjectCommands
	EnvironmentCommands = models.EnvironmentCommands
	EnvConfig           = models.EnvConfig
	Service             = models.Service
	ServiceCommands     = models.ServiceCommands
	SourceConfig        = models.SourceConfig
	DockerConfig        = models.DockerConfig
)

// LoadDeps rejects a `.raioz.json` and points at `raioz migrate yaml`, the
// only command that can read one (ADR-038).
func LoadDeps(path string) (*Deps, []string, error) {
	return nil, nil, raiozerrors.New(
		raiozerrors.ErrCodeLegacyJSONFormat,
		i18n.T("error.json_format_removed"),
	).
		WithContext("path", path).
		WithSuggestion(i18n.T("error.json_format_removed.suggestion"))
}

// FilterByProfile filters services and infra by the given profile.
// Services/infra with no profiles are always included; otherwise only those matching the profile are included.
func FilterByProfile(deps *Deps, profile string) *Deps {
	filtered := &Deps{
		Workspace:          deps.Workspace,
		Network:            deps.Network,
		Project:            deps.Project,
		Profiles:           deps.Profiles,
		Services:           make(map[string]Service),
		Infra:              make(map[string]InfraEntry),
		Env:                deps.Env,
		ProjectComposePath: deps.ProjectComposePath,
		Proxy:              deps.Proxy,
		ProxyConfig:        deps.ProxyConfig,
		PreHook:            deps.PreHook,
		PreUpHook:          deps.PreUpHook,
		PostHook:           deps.PostHook,
	}

	for name, svc := range deps.Services {
		if svc.Enabled != nil && !*svc.Enabled {
			continue
		}
		if len(svc.Profiles) == 0 {
			filtered.Services[name] = svc
		} else {
			for _, p := range svc.Profiles {
				if p == profile {
					filtered.Services[name] = svc
					break
				}
			}
		}
	}

	for name, entry := range deps.Infra {
		profs := entry.Profiles()
		if len(profs) == 0 {
			filtered.Infra[name] = entry
		} else {
			for _, p := range profs {
				if p == profile {
					filtered.Infra[name] = entry
					break
				}
			}
		}
	}

	return filtered
}

// FilterByProfiles filters services and infra by a list of profiles.
// Items with no profiles are always included; otherwise included if any profile matches.
func FilterByProfiles(deps *Deps, profiles []string) *Deps {
	if len(profiles) == 0 {
		return deps
	}
	allowed := make(map[string]bool)
	for _, p := range profiles {
		allowed[p] = true
	}
	filtered := &Deps{
		Workspace:          deps.Workspace,
		Network:            deps.Network,
		Project:            deps.Project,
		Profiles:           deps.Profiles,
		Services:           make(map[string]Service),
		Infra:              make(map[string]InfraEntry),
		Env:                deps.Env,
		ProjectComposePath: deps.ProjectComposePath,
		Proxy:              deps.Proxy,
		ProxyConfig:        deps.ProxyConfig,
		PreHook:            deps.PreHook,
		PreUpHook:          deps.PreUpHook,
		PostHook:           deps.PostHook,
	}
	for name, svc := range deps.Services {
		if svc.Enabled != nil && !*svc.Enabled {
			continue
		}
		if len(svc.Profiles) == 0 {
			filtered.Services[name] = svc
		} else {
			for _, p := range svc.Profiles {
				if allowed[p] {
					filtered.Services[name] = svc
					break
				}
			}
		}
	}
	for name, entry := range deps.Infra {
		profs := entry.Profiles()
		if len(profs) == 0 {
			filtered.Infra[name] = entry
		} else {
			for _, p := range profs {
				if allowed[p] {
					filtered.Infra[name] = entry
					break
				}
			}
		}
	}
	return filtered
}
