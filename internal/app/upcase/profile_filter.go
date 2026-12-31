package upcase

import (
	"slices"
	"strings"

	"raioz/internal/config"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/output"
)

// filterByProfile applies --profile. A name no service declares is an error:
// starting something else than what was asked would hide the typo.
func filterByProfile(deps *models.Deps, profile string, only []string) (*models.Deps, error) {
	if profile == "" {
		return deps, nil
	}
	declared := config.DeclaredProfiles(deps)
	if !slices.Contains(declared, profile) {
		suggestion := i18n.T("error.profile_none_declared_suggestion")
		if len(declared) > 0 {
			suggestion = i18n.T("error.profile_not_found_suggestion", strings.Join(declared, ", "))
		}
		return nil, errors.New(errors.ErrCodeInvalidField, i18n.T("error.profile_not_found", profile)).
			WithSuggestion(suggestion)
	}

	selected := config.SelectProfile(deps, profile)
	for _, name := range only {
		_, existed := deps.Services[name]
		if _, kept := selected.Services[name]; existed && !kept {
			return nil, errors.New(
				errors.ErrCodeInvalidField, i18n.T("error.only_outside_profile", name, profile),
			).WithSuggestion(i18n.T("error.only_outside_profile_suggestion"))
		}
	}
	output.PrintInfo(i18n.T("up.validate.using_profile", profile, len(selected.Services), len(deps.Services)))
	return selected, nil
}
