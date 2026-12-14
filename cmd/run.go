package cmd

import (
	"fmt"
	"runtime/debug"

	"2g2g/internal/config"
	"2g2g/internal/engine"

	"github.com/spf13/cobra"
)

var (
	dryRun   bool
	maxMemMB uint64
)

var runCmd = &cobra.Command{
	Use:   "run <config.yaml>",
	Short: "Executes the pipeline defined in the YAML file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := args[0]

		maxBytes := maxMemMB * 1024 * 1024
		debug.SetMemoryLimit(int64(maxBytes))

		cfg, err := config.Load(cfgPath)
		if err != nil {
			return fmt.Errorf("❌ configuration error: %w", err)
		}

		opts := engine.Options{
			DryRun:    dryRun,
			MaxMemory: maxBytes,
			Verbose:   verbose,
		}

		if err := engine.Run(cfg, opts); err != nil {
			return fmt.Errorf("❌ execution failure: %w", err)
		}

		if !dryRun {
			fmt.Printf("✅ Finished -> %s\n", cfg.To.File)
		}
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulates the pipeline without writing any file to disk")
	runCmd.Flags().Uint64Var(&maxMemMB, "max-memory", 256, "Maximum memory budget in MB before switching to disk")
	rootCmd.AddCommand(runCmd)
}
