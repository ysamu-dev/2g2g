package cmd

import (
	"fmt"

	"2g2g/internal/config"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate <config.yaml>",
	Short: "Validates the syntax and structure of a configuration file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := args[0]
		if _, err := config.Load(cfgPath); err != nil {
			return fmt.Errorf("❌ invalid configuration: %w", err)
		}
		fmt.Printf("✅ Valid configuration (%s)\n", cfgPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
