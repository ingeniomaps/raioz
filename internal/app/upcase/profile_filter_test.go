package upcase

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"raioz/internal/domain/models"
	"raioz/internal/mocks"
)

func TestApplyFiltersProfile(t *testing.T) {
	initI18nUp(t)

	svc := func(profiles, dependsOn []string) models.Service {
		return models.Service{Profiles: profiles, DependsOn: dependsOn}
	}
	tests := []struct {
		name     string
		profile  string
		only     []string
		want     []string
		wantDeps int
		wantErr  string
	}{
		{"no profile starts everything", "", nil, []string{"api", "etl", "loner", "web", "worker"}, 2, ""},
		{"tagged, untagged and what they need", "front", nil, []string{"api", "loner", "web"}, 2, ""},
		{"one of several tags is enough", "data", nil, []string{"etl", "loner"}, 2, ""},
		{"only narrows the profile", "front", []string{"web"}, []string{"api", "web"}, 1, ""},
		{"unknown profile", "frnt", nil, nil, 0, "frnt"},
		{"only outside the profile", "front", []string{"worker"}, nil, 0, "worker"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := validDeps()
			deps.Services = map[string]models.Service{
				"api":    svc([]string{"back"}, []string{"db"}),
				"web":    svc([]string{"front"}, []string{"api"}),
				"worker": svc([]string{"back"}, []string{"db"}),
				"etl":    svc([]string{"back", "data"}, nil),
				"loner":  svc(nil, nil),
			}
			deps.Infra = map[string]models.InfraEntry{"db": {}, "unused": {}}
			uc := NewUseCase(&Dependencies{ConfigLoader: &mocks.MockConfigLoader{
				ValidateFeatureFlagsFunc: func(*models.Deps) error { return nil },
				FilterByFeatureFlagsFunc: func(
					d *models.Deps, _ string, _ map[string]string,
				) (*models.Deps, []string) {
					return d, nil
				},
			}})

			got, err := uc.applyFilters(deps, tt.profile, tt.only)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one naming %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if names := slices.Sorted(maps.Keys(got.Services)); !slices.Equal(names, tt.want) {
				t.Errorf("services = %v, want %v", names, tt.want)
			}
			if len(got.Infra) != tt.wantDeps {
				t.Errorf("dependencies = %d, want %d", len(got.Infra), tt.wantDeps)
			}
		})
	}
}
