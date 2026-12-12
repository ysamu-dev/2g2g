package cmd

import (
	"fmt"

	"2g2g/internal/config"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate <config.yaml>",
	Short: "Valide la syntaxe et la structure d'un fichier de configuration",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := args[0]
		if _, err := config.Load(cfgPath); err != nil {
			return fmt.Errorf("❌ configuration invalide : %w", err)
		}
		fmt.Printf("✅ Configuration valide (%s)\n", cfgPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
