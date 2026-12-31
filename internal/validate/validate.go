package validate

import (
	"fmt"
	"regexp"

	"raioz/internal/docker"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/logging"
)

var profileNameRegex = regexp.MustCompile(`^[a-z0-9-]+$`)

func All(deps *models.Deps) error {
	// Business logic validation
	if err := validateProject(deps); err != nil {
		return err
	}

	if err := validateServices(deps); err != nil {
		return err
	}

	if err := validateInfra(deps); err != nil {
		return err
	}

	if err := validateDependencies(deps); err != nil {
		return err
	}

	// Validate compatibility (warnings only, don't fail validation)
	compatIssues, err := ValidateCompatibility(deps)
	if err != nil {
		return errors.New(
			errors.ErrCodeCompatibilityError,
			"Compatibility validation failed",
		).WithSuggestion(
			"Check service dependencies and version compatibility. " +
				"Review the compatibility warnings for details.",
		).WithError(err)
	}

	// Only fail on errors, not warnings
	if HasCompatibilityErrors(compatIssues) {
		return errors.New(
			errors.ErrCodeCompatibilityError,
			fmt.Sprintf("Compatibility errors detected:\n%s", FormatCompatibilityIssues(compatIssues)),
		).WithSuggestion(
			"Resolve the compatibility issues shown above. " +
				"Check service versions, dependencies, and ensure all required services are defined.",
		)
	}

	// Show warnings if any
	if len(compatIssues) > 0 {
		logging.Warn("Compatibility warnings", "warnings", FormatCompatibilityIssues(compatIssues))
	}

	return nil
}

func validateProject(deps *models.Deps) error {
	if deps.Project.Name == "" {
		return errors.New(
			errors.ErrCodeMissingField,
			"Project name is required",
		).WithSuggestion(
			"Add `project: <name>` to raioz.yaml.",
		)
	}
	networkName := deps.Network.GetName()
	if networkName == "" {
		return errors.New(
			errors.ErrCodeMissingField,
			"Project network is required",
		).WithSuggestion(
			"Add `network: <name>` to raioz.yaml.",
		)
	}

	// Validate project name follows naming convention
	if err := docker.ValidateName(deps.Project.Name, docker.MaxContainerNameLength); err != nil {
		return errors.New(
			errors.ErrCodeInvalidField,
			fmt.Sprintf("Project name validation failed: %v", err),
		).WithSuggestion(
			"Project name must be a valid Docker resource name. "+
				"Use lowercase letters, numbers, hyphens, and underscores only. "+
				"Maximum length is 63 characters.",
		).WithContext("project_name", deps.Project.Name).WithError(err)
	}

	// Validate network name follows naming convention
	if err := docker.ValidateNetworkName(networkName); err != nil {
		return errors.New(
			errors.ErrCodeInvalidField,
			fmt.Sprintf("Project network name validation failed: %v", err),
		).WithSuggestion(
			"Network name must be a valid Docker network name. "+
				"Use lowercase letters, numbers, hyphens, and underscores only.",
		).WithContext("network_name", networkName).WithError(err)
	}

	return nil
}
