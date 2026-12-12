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
	Short: "Exécute le pipeline défini dans le fichier YAML",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := args[0]

		maxBytes := maxMemMB * 1024 * 1024
		debug.SetMemoryLimit(int64(maxBytes))

		cfg, err := config.Load(cfgPath)
		if err != nil {
			return fmt.Errorf("❌ erreur de configuration : %w", err)
		}

		opts := engine.Options{
			DryRun:    dryRun,
			MaxMemory: maxBytes,
			Verbose:   verbose,
		}

		if err := engine.Run(cfg, opts); err != nil {
			return fmt.Errorf("❌ échec de l'exécution : %w", err)
		}

		if !dryRun {
			fmt.Printf("✅ Terminé -> %s\n", cfg.To.File)
		}
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simule le pipeline sans écrire de fichier sur le disque")
	runCmd.Flags().Uint64Var(&maxMemMB, "max-memory", 256, "Budget mémoire maximum en Mo avant bascule disque")
	rootCmd.AddCommand(runCmd)
}
