package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version est injectée lors de la compilation via -ldflags.
var Version = "1.0.0"

var verbose bool

var rootCmd = &cobra.Command{
	Use:     "2g2g",
	Version: Version,
	Short:   "2g2g (Go2Get + Get2Go) — Command-line (CLI) micro-ETL extensible via WebAssembly",
	Long: `2g2g is a CLI tool for extracting, aggregating, and transforming files 
(1-to-1 and N-to-1 modes) using a YAML configuration and WebAssembly plugins.`,
	SilenceUsage:  true, // N'affiche pas l'aide (--help) quand RunE échoue
	SilenceErrors: true, // Empêche Cobra d'afficher l'erreur avant ton propre fmt.Fprintln
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable detailed logs")
}
