package cmd

import (
	"fmt"
	"os"

	"github.com/ysamu-dev/2g2g/v2/internal/config"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate <config.yaml>",
	Short: "Validates the syntax and structure of a configuration file",
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(1)(cmd, args); err != nil {
			return &ExitError{Code: 2, Err: err}
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := config.Load(args[0]); err != nil {
			return &ExitError{
				Code: 2,
				Err:  fmt.Errorf("❌ invalid configuration: %w", err),
			}
		}
		if verbose {
			fmt.Fprintf(os.Stderr, "✅ Valid configuration: %s\n", args[0])
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
