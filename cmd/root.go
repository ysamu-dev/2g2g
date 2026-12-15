package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version est injectée lors de la compilation via -ldflags.
var Version = "1.0.0"

var verbose bool

// ExitError permet de retourner un code de sortie POSIX spécifique (1 = exécution, 2 = config/usage).
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error {
	return e.Err
}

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
		var exitErr *ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		os.Exit(1)
	}
	// return code 0, implicit
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable detailed logs on stderr")

	// Si Cobra détecte une erreur de flag (ex: --flag-inconnu), renvoyer le code 2.
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return &ExitError{Code: 2, Err: err}
	})
}
