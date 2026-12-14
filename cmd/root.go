package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var verbose bool

var rootCmd = &cobra.Command{
	Use:   "2g2g",
	Short: "2g2g (Go2Get + Get2Go) — Micro-ETL CLI extensible via WebAssembly",
	Long: `2g2g est un outil CLI permettant d'extraire, agréger et transformer des fichiers 
(modes 1-1 et N-1) via une configuration YAML et des plugins WebAssembly.`,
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
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Active les logs détaillés")
}
