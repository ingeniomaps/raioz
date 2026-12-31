package cli

import (
	"context"
	"os"

	"raioz/internal/app"
	"raioz/internal/config"
	"raioz/internal/errors"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:          "check",
	Short:        "Validate raioz.yaml without starting anything",
	SilenceUsage: true,
	Long:         "Validate the configuration without starting anything.",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		defer func() {
			if panicErr := errors.RecoverPanic("raioz check"); panicErr != nil {
				err = panicErr
			}
		}()

		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}

		if configPath == "" && projectName != "" {
			resolved, resolveErr := ResolveProjectConfigPath(configPath, projectName)
			if resolveErr != nil {
				return resolveErr
			}
			configPath = resolved
		}

		// A meta config has no services of its own: check what it names.
		if path := ResolveConfigPath(configPath); path != AutoDetectMarker {
			if meta, isMeta, metaErr := config.LoadMetaConfig(path); isMeta {
				if metaErr != nil {
					return errors.New(errors.ErrCodeInvalidConfig, metaErr.Error()).
						WithSuggestion(errors.SuggestionOr(metaErr, ""))
				}
				return app.CheckMeta(meta)
			}
		}

		deps := newDependencies()
		checkUseCase := app.NewCheckUseCase(deps)

		result, err := checkUseCase.Execute(ctx, app.CheckOptions{
			ProjectName: projectName,
			ConfigPath:  configPath,
		})
		if err != nil {
			return err
		}

		if result.HasIssues {
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	checkCmd.Flags().StringVarP(&configPath, "file", "f", "", "Path to config file")
	checkCmd.Flags().StringVarP(&projectName, "project", "p", "", "Project name (alternative to --file)")
}
