package cmd

import (
	"fmt"
	"os"

	"github.com/ysamu-dev/2g2g/v2/internal/config"
	"github.com/ysamu-dev/2g2g/v2/internal/engine"
	"github.com/ysamu-dev/2g2g/v2/internal/template"

	"github.com/spf13/cobra"
)

var (
	dryRun     bool
	maxMemory  uint64
	limit      int
	toTemplate string
)

var runCmd = &cobra.Command{
	Use:   "run <config.yaml>",
	Short: "Executes the pipeline defined in the YAML file",
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return &ExitError{Code: 2, Err: err}
		}
		if limit < 0 {
			return &ExitError{Code: 2, Err: fmt.Errorf("--limit must be greater than or equal to 0")}
		}
		if toTemplate != "" && !template.IsInline(toTemplate) {
			if _, err := os.Stat(toTemplate); err != nil {
				return &ExitError{
					Code: 2,
					Err:  fmt.Errorf("template file not found (%s): %w", toTemplate, err),
				}
			}
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(args[0])
		if err != nil {
			return &ExitError{
				Code: 2,
				Err:  fmt.Errorf("❌ invalid configuration: %w", err),
			}
		}

		opts := engine.Options{
			DryRun:     dryRun,
			MaxMemory:  maxMemory * 1024 * 1024, // Conversion Mo -> octets
			Verbose:    verbose,
			Limit:      limit,
			ToTemplate: toTemplate,
		}

		if err := engine.Run(cfg, opts); err != nil {
			return &ExitError{
				Code: 1,
				Err:  fmt.Errorf("❌ pipeline execution failure: %w", err),
			}
		}
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulates the pipeline without writing any file to disk")
	runCmd.Flags().Uint64Var(&maxMemory, "max-memory", 256, "Maximum memory budget in MB before switching to disk")
	runCmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of output items (0 means unlimited)")
	runCmd.Flags().StringVar(&toTemplate, "to-template", "", "Path to a Go template file or inline template string for output rendering")
	rootCmd.AddCommand(runCmd)
}
