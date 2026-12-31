package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"raioz/internal/config"
	"raioz/internal/domain/models"
	"raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/output"

	"gopkg.in/yaml.v3"

	"github.com/spf13/cobra"
)

var migrateYAMLFrom string
var migrateYAMLOutput string
var migrateYAMLForce bool

var migrateYAMLCmd = &cobra.Command{
	Use:   "yaml",
	Short: "Convert .raioz.json to raioz.yaml",
	Long:  "Convert an existing .raioz.json config to the new raioz.yaml format.",
	RunE: func(cmd *cobra.Command, args []string) error {
		from := migrateYAMLFrom
		if from == "" {
			from = ".raioz.json"
		}

		deps, err := loadLegacyJSON(from)
		if err != nil {
			return fmt.Errorf("failed to load %s: %w", from, err)
		}

		// Convert to new YAML format
		cfg := depsToYAMLConfig(deps)

		// Marshal to YAML
		data, err := yaml.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("failed to generate YAML: %w", err)
		}

		out := migrateYAMLOutput
		if out == "" {
			out = "raioz.yaml"
		}

		if _, statErr := os.Stat(out); statErr == nil && !migrateYAMLForce {
			return errors.New(
				errors.ErrCodeInvalidConfig,
				i18n.T("error.migrate_output_exists", out),
			).WithSuggestion(i18n.T("error.migrate_output_exists_suggestion"))
		}
		if err := os.WriteFile(out, data, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", out, err)
		}

		output.PrintSuccess(i18n.T("migrate.generated", out, from))
		output.PrintInfo(i18n.T("output.migrate_yaml_delete_hint", from))
		return nil
	},
}

func init() {
	migrateCmd.AddCommand(migrateYAMLCmd)
	migrateYAMLCmd.Flags().StringVar(&migrateYAMLFrom, "from", "", "Path to .raioz.json (default: .raioz.json)")
	migrateYAMLCmd.Flags().StringVarP(&migrateYAMLOutput, "output", "o", "", "Output path (default: raioz.yaml)")
	migrateYAMLCmd.Flags().BoolVar(&migrateYAMLForce, "force", false, "Overwrite the output file if it exists")
}

// depsToYAMLConfig converts an old Deps struct to the new RaiozConfig format.
func depsToYAMLConfig(deps *models.Deps) config.RaiozConfig {
	cfg := config.RaiozConfig{
		Version:   config.CurrentSchemaVersion,
		Project:   deps.Project.Name,
		Workspace: deps.Workspace,
		Services:  make(map[string]config.YAMLService),
		Deps:      make(map[string]config.YAMLDependency),
	}

	// Convert services
	for name, svc := range deps.Services {
		// A legacy service that only names an image has no code behind
		// it: in raioz.yaml that is a dependency, and a service without
		// `path:` or `git:` does not load.
		if svc.Source.Kind == "image" {
			imageRef := svc.Source.Image
			if svc.Source.Tag != "" {
				imageRef += ":" + svc.Source.Tag
			}
			dep := config.YAMLDependency{Image: imageRef}
			if svc.Docker != nil {
				dep.Expose, dep.Publish = publishFromComposePorts(svc.Docker.Ports)
				dep.Volumes = config.YAMLStringSlice(svc.Docker.Volumes)
			}
			cfg.Deps[name] = dep
			continue
		}

		yamlSvc := config.YAMLService{
			DependsOn: config.YAMLStringSlice(svc.GetDependsOn()),
		}

		switch svc.Source.Kind {
		case "git":
			yamlSvc.Git = svc.Source.Repo
			yamlSvc.Branch = svc.Source.Branch
			if svc.Source.Path != "" {
				yamlSvc.Path = svc.Source.Path
			}
		case "local":
			yamlSvc.Path = svc.Source.Path
		}

		if svc.Docker != nil && len(svc.Docker.Ports) > 0 {
			yamlSvc.Ports = config.YAMLStringSlice(svc.Docker.Ports)
		}

		cfg.Services[name] = yamlSvc
	}

	// Convert infra to dependencies
	for name, entry := range deps.Infra {
		if entry.Inline != nil {
			imageRef := entry.Inline.Image
			if entry.Inline.Tag != "" {
				imageRef += ":" + entry.Inline.Tag
			}

			dep := config.YAMLDependency{
				Image: imageRef,
			}
			// `ports:` is the legacy spelling; the file this writes should
			// not open with a deprecation warning.
			dep.Expose, dep.Publish = publishFromComposePorts(entry.Inline.Ports)
			if len(entry.Inline.Volumes) > 0 {
				dep.Volumes = config.YAMLStringSlice(entry.Inline.Volumes)
			}

			cfg.Deps[name] = dep
		}
	}

	return cfg
}

// loadLegacyJSON reads a `.raioz.json`. It stays private to this package on
// purpose: `raioz migrate yaml` is the only command that may read the format
// (ADR-038).
func loadLegacyJSON(path string) (*models.Deps, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read legacy config %q: %w", path, err)
	}

	var legacy struct {
		// The oldest files declared the network inside the project.
		Project struct {
			Name    string               `json:"name"`
			Network models.NetworkConfig `json:"network"`
		} `json:"project"`
		Network   models.NetworkConfig         `json:"network"`
		Workspace string                       `json:"workspace"`
		Services  map[string]models.Service    `json:"services"`
		Infra     map[string]models.InfraEntry `json:"infra"`
	}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, fmt.Errorf("parse legacy config %q: %w", path, err)
	}

	network := legacy.Network
	if network.Name == "" {
		network = legacy.Project.Network
	}
	return &models.Deps{
		Workspace: legacy.Workspace,
		Network:   network,
		Project:   models.Project{Name: legacy.Project.Name},
		Services:  legacy.Services,
		Infra:     legacy.Infra,
	}, nil
}
