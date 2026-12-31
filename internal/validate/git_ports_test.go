package validate

import (
	"testing"

	"raioz/internal/domain/models"
)

// A git service's docker block only carries what the user wrote next to it
// (`ports:`); how the service runs comes from the checkout.
func TestValidateServices_GitServiceWithPorts(t *testing.T) {
	deps := &models.Deps{
		Services: map[string]models.Service{
			"web": {
				Source: models.SourceConfig{Kind: "git", Repo: "https://example.com/web.git", Path: "./web"},
				Docker: &models.DockerConfig{Ports: []string{"8080:3000"}},
			},
		},
	}
	if err := validateServices(deps); err != nil {
		t.Errorf("ports on a git service must be accepted, got %v", err)
	}
}
