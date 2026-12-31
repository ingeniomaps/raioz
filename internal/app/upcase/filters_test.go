package upcase

import (
	"testing"

	"raioz/internal/domain/models"
	"raioz/internal/mocks"
)

func TestApplyFiltersNoProfile(t *testing.T) {
	initI18nUp(t)

	deps := validDeps()

	uc := NewUseCase(&Dependencies{
		ConfigLoader: &mocks.MockConfigLoader{
			ValidateFeatureFlagsFunc: func(deps *models.Deps) error {
				return nil
			},
			FilterByFeatureFlagsFunc: func(deps *models.Deps, profile string, envVars map[string]string) (*models.Deps, []string) {
				return deps, nil
			},
		},
	})

	result, err := uc.applyFilters(deps, "", nil)
	if err != nil {
		t.Fatalf("applyFilters() error: %v", err)
	}
	if len(result.Services) != 1 {
		t.Errorf("expected 1 service, got %d", len(result.Services))
	}
}

func TestApplyFiltersNoServicesNoInfraNoCommands(t *testing.T) {
	initI18nUp(t)

	deps := &models.Deps{
		Project:  models.Project{Name: "empty"},
		Services: map[string]models.Service{},
		Infra:    map[string]models.InfraEntry{},
	}

	uc := NewUseCase(&Dependencies{
		ConfigLoader: &mocks.MockConfigLoader{
			ValidateFeatureFlagsFunc: func(deps *models.Deps) error {
				return nil
			},
			FilterByFeatureFlagsFunc: func(deps *models.Deps, profile string, envVars map[string]string) (*models.Deps, []string) {
				return deps, nil
			},
		},
	})

	_, err := uc.applyFilters(deps, "", nil)
	if err == nil {
		t.Error("expected error when no services, infra, or commands")
	}
}
