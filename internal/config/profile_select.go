package config

import (
	"slices"
	"sort"
)

// DeclaredProfiles lists the profiles the services declare, sorted.
func DeclaredProfiles(deps *Deps) []string {
	var names []string
	for _, svc := range deps.Services {
		for _, p := range svc.Profiles {
			if !slices.Contains(names, p) {
				names = append(names, p)
			}
		}
	}
	sort.Strings(names)
	return names
}

// SelectProfile keeps the services of the profile, the ones without any
// profile, whatever those depend on, and every dependency.
func SelectProfile(deps *Deps, profile string) *Deps {
	var requested []string
	for name, svc := range deps.Services {
		if len(svc.Profiles) == 0 || slices.Contains(svc.Profiles, profile) {
			requested = append(requested, name)
		}
	}
	for name := range deps.Infra {
		requested = append(requested, name)
	}
	services, infra := ResolveDependencies(deps, requested)
	return FilterByServices(deps, services, infra)
}
