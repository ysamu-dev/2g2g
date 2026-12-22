package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [formats|actions|expressions] [name]",
	Short: "Lists supported file formats, native actions, and expression syntax (with detailed view)",
	Long: `Lists supported file formats, native pipeline actions, and expression syntax.

Provide a category to filter the overview, or pass a specific item name as a second
argument to inspect all available parameters, behavior notes, and YAML examples:

  2g2g list actions sort
  2g2g list formats toml
  2g2g list expressions functions`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) > 2 {
			return &ExitError{
				Code: 2,
				Err:  fmt.Errorf("accepts at most 2 arguments, received %d", len(args)),
			}
		}
		if len(args) >= 1 {
			category := strings.ToLower(args[0])
			switch category {
			case "formats", "actions", "expressions":
			default:
				return &ExitError{
					Code: 2,
					Err:  fmt.Errorf("unknown category %q: expected 'formats', 'actions', or 'expressions'", args[0]),
				}
			}
		}
		return nil
	},
	ValidArgsFunction: completeListArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()

		if len(args) == 0 {
			printFormats(out)
			fmt.Fprintln(out)
			printActions(out)
			fmt.Fprintln(out)
			printExpressions(out)
			return nil
		}

		category := strings.ToLower(args[0])

		if len(args) == 1 {
			switch category {
			case "formats":
				printFormats(out)
			case "actions":
				printActions(out)
			case "expressions":
				printExpressions(out)
			}
			return nil
		}

		// Niveau 2 : 2g2g list <category> <item>
		item := args[1]
		switch category {
		case "formats":
			return printFormatDetail(out, item)
		case "actions":
			return printActionDetail(out, item)
		default: // "expressions" (déjà validé par Args)
			return printExpressionDetail(out, item)
		}
	},
}

func completeListArgs(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return []string{
			"formats\tList supported input/output file formats",
			"actions\tList native pipeline actions and parameters",
			"expressions\tList expr operators, functions, and examples",
		}, cobra.ShellCompDirectiveNoFileComp
	}
	if len(args) == 1 {
		switch strings.ToLower(args[0]) {
		case "actions":
			return availableActionCompletions(), cobra.ShellCompDirectiveNoFileComp
		case "formats":
			return availableFormatCompletions(), cobra.ShellCompDirectiveNoFileComp
		case "expressions":
			return availableExpressionCompletions(), cobra.ShellCompDirectiveNoFileComp
		}
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func printIndentedBlock(w io.Writer, content string, indent string) {
	for _, line := range strings.Split(strings.TrimRight(content, "\n"), "\n") {
		fmt.Fprintf(w, "%s%s\n", indent, line)
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
}
