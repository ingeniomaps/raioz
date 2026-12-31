package cli

import (
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"raioz/internal/app"
	"raioz/internal/errors"
	"raioz/internal/i18n"
	"raioz/internal/logging"
	"raioz/internal/naming"
	"raioz/internal/output"

	"github.com/spf13/cobra"
)

var (
	logLevel string
	logJSON  bool
	langFlag string
)

var rootCmd = &cobra.Command{
	Use:   "raioz",
	Short: "Raioz local microservices orchestrator",
	// Don't show usage/help on execution errors.
	SilenceUsage: true,
	// Execute below prints the error itself, formatted with its code,
	// context and suggestion. Cobra's own one-line "Error: <msg>" was
	// printing the same sentence again, immediately above the useful
	// version, on every failing command.
	SilenceErrors: true,
}

// Execute is the CLI entrypoint. Wraps the cobra root command in a
// context that cancels on SIGINT/SIGTERM so every cmd.Run/RunE that
// reads cmd.Context() observes user interrupts. ADR-026:
// without this, Ctrl+C during a recursive sibling spawn (ADR-008
// mode A) left children running.
func Execute() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(reportError(os.Stderr, err))
	}
}

// reportError prints the final error and returns the exit code. It goes to
// stderr so a script reading `--json` never gets text on stdout.
func reportError(w io.Writer, err error) int {
	_, _ = fmt.Fprint(w, errors.FormatError(err))
	var exit *app.ExitCodeError
	if stderrors.As(err, &exit) {
		return exit.Code
	}
	return 1
}

func init() {
	// Detect --lang flag early from os.Args so i18n is initialized
	// with the right language before Cobra renders help text.
	langOverride := detectLangFlag()

	// Initialize i18n before anything else
	i18n.Init(langOverride)

	// Initialize logging from environment or use defaults
	logging.InitFromEnv()

	// Add global flags
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "", "Set log level (debug, info, warn, error, off)")
	rootCmd.PersistentFlags().BoolVar(&logJSON, "log-json", false, "Output logs in JSON format")
	rootCmd.PersistentFlags().StringVar(&langFlag, "lang", "", "Override display language (en, es)")

	// Hook to update logging and language when flags are parsed
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if logLevel != "" {
			logging.SetLevel(logging.ParseLogLevel(logLevel))
		}
		if logJSON {
			logging.SetJSONFormat(true)
		}
		if langFlag != "" {
			// An unknown language is a typo, not a preference: falling
			// back in silence showed English to someone who asked for
			// something else and never said why.
			if err := i18n.SetLang(langFlag); err != nil {
				return errors.New(
					errors.ErrCodeInvalidField,
					i18n.T("lang.invalid", langFlag, strings.Join(i18n.Available(), ", ")),
				)
			}
		}
		// ADR-021: warn (once) when the binary has no version stamps.
		// Skip for `raioz version`, which already prints "(Development
		// build)" — duplicating the warning there is noise.
		if cmd.Name() != "version" {
			MaybePrintDevBuildWarning()
		}
		// ADR-022: best-effort migration of legacy state dirs.
		// Successes log at info; skipped/failed sources escalate
		// to PrintWarning so the user notices their pre-upgrade
		// audit log / workspace state did not move.
		notes, migrErr := naming.MigrateLegacyStateDirs()
		if migrErr != nil {
			output.PrintWarning(i18n.T("warning.state_migration_failed", migrErr.Error()))
		}
		for _, n := range notes {
			if strings.HasPrefix(n, naming.MigrationSkippedPrefix) {
				output.PrintWarning(n)
			} else {
				logging.Info(n)
			}
		}
		return nil
	}

	rootCmd.AddCommand(upCmd)
	rootCmd.AddCommand(downCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(portsCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(cleanCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(ciCmd)
	rootCmd.AddCommand(compareCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(ignoreCmd)
	rootCmd.AddCommand(langCmd)
	rootCmd.AddCommand(restartCmd)
	rootCmd.AddCommand(execCmd)
	rootCmd.AddCommand(volumesCmd)
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(proxyCmd)
	rootCmd.AddCommand(devCmd)
	rootCmd.AddCommand(graphCmd)
	rootCmd.AddCommand(snapshotCmd)
	rootCmd.AddCommand(tunnelCmd)
	rootCmd.AddCommand(dashboardCmd)
	rootCmd.AddCommand(envCmd)
	rootCmd.AddCommand(cloneCmd)
	rootCmd.AddCommand(hostsCmd)
	rootCmd.AddCommand(switchCmd)
	rootCmd.AddCommand(yamlCmd)
}

// detectLangFlag scans os.Args for --lang <value> or --lang=<value> before
// Cobra parses flags, so i18n can be initialized with the right language.
func detectLangFlag() string {
	for i, arg := range os.Args {
		if arg == "--lang" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
		if len(arg) > 7 && arg[:7] == "--lang=" {
			return arg[7:]
		}
	}
	return ""
}
