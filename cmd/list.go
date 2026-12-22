package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/ysamu-dev/2g2g/internal/engine/action"
	"github.com/ysamu-dev/2g2g/internal/format"

	"github.com/spf13/cobra"
)

// actionDoc décrit l'aide et l'exemple YAML minimal d'une action native.
type actionDoc struct {
	Summary string
	Example string
}

var nativeActionDocs = map[string]actionDoc{
	"coerce": {
		Summary: "Converts specified 'fields' to target types ('int', 'float', 'bool', 'string')",
		Example: "- action: coerce\n  params:\n    fields:\n      age: \"int\"\n      price: \"float\"",
	},
	"compute": {
		Summary: "Evaluates a dynamic expression and assigns the result to a field",
		Example: "- action: compute\n  params:\n    field: \"full_name\"\n    expression: \"first_name + ' ' + last_name\"",
	},
	"dedup": {
		Summary: "Removes duplicate items based on 'field' or 'fields' (keep: first|last)",
		Example: "- action: dedup\n  params:\n    field: \"email\"\n    keep: \"first\"",
	},
	"fill": {
		Summary: "Fills missing, null, or empty string fields with default values from 'fields'",
		Example: "- action: fill\n  params:\n    fields:\n      role: \"guest\"\n      country: \"FR\"",
	},
	"filter": {
		Summary: "Keeps only items matching a boolean condition",
		Example: "- action: filter\n  params:\n    condition: \"age >= 18 && active == true\"",
	},
	"flatten": {
		Summary: "Flattens nested objects into single-level keys using 'separator' (default '.')",
		Example: "- action: flatten\n  params:\n    separator: \"_\"",
	},
	"hash": {
		Summary: "Pseudonymizes sensitive 'fields' using a cryptographic digest ('sha256', 'sha512', 'sha1') and optional 'salt'",
		Example: "- action: hash\n  params:\n    fields: [\"email\"]\n    algorithm: \"sha256\"",
	},
	"lookup": {
		Summary: "Enriches items by joining with an external file/glob ('from') on 'local=foreign' key ('on')",
		Example: "- action: lookup\n  params:\n    from: \"data/clients.csv\"\n    on: \"client_id=id\"\n    as: \"client\"",
	},
	"mask": {
		Summary: "Masks sensitive 'fields' with a fixed 'replacement' or partial 'keep_last' characters",
		Example: "- action: mask\n  params:\n    fields: [\"email\", \"iban\"]\n    keep_last: 4",
	},
	"omit": {
		Summary: "Removes the specified list of 'fields' from each item",
		Example: "- action: omit\n  params:\n    fields: [\"_temp_key\", \"password\"]",
	},
	"pick": {
		Summary: "Keeps only the specified list of 'fields' on each item",
		Example: "- action: pick\n  params:\n    fields: [\"id\", \"email\", \"total\"]",
	},
	"rename": {
		Summary: "Renames item keys according to 'mapping' (old -> new)",
		Example: "- action: rename\n  params:\n    mapping:\n      first_name: \"prenom\"\n      last_name: \"nom\"",
	},
	"sort": {
		Summary: "Sorts items by 'field', dynamic 'expression', or multi-column 'by' (e.g. [\"name:asc\", \"age:desc\"])",
		Example: "- action: sort\n  params:\n    by: [\"name:asc\", \"age:desc\"]",
	},
	"summarize": {
		Summary: "Groups items by 'by' fields and computes 'aggregations' (count, sum, avg, min, max)",
		Example: "- action: summarize\n  params:\n    by: [\"dept\"]\n    aggregations:\n      total: \"count()\"\n      budget: \"sum(salary)\"",
	},
	"unwind": {
		Summary: "Expands an array 'field' into one item per element (with optional 'as' target field)",
		Example: "- action: unwind\n  params:\n    field: \"tags\"\n    as: \"tag\"",
	},
}

var listCmd = &cobra.Command{
	Use:   "list [formats|actions|expressions]",
	Short: "Lists supported file formats, native actions, and expression examples",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) > 1 {
			return &ExitError{
				Code: 2,
				Err:  fmt.Errorf("accepts at most 1 argument, received %d", len(args)),
			}
		}
		if len(args) == 1 {
			switch strings.ToLower(args[0]) {
			case "formats", "actions", "expressions":
				return nil
			default:
				return &ExitError{
					Code: 2,
					Err:  fmt.Errorf("unknown category %q: expected 'formats', 'actions', or 'expressions'", args[0]),
				}
			}
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		category := "all"
		if len(args) == 1 {
			category = strings.ToLower(args[0])
		}

		out := cmd.OutOrStdout()

		if category == "all" || category == "formats" {
			printFormats(out)
		}
		if category == "all" || category == "actions" {
			if category == "all" {
				fmt.Fprintln(out)
			}
			printActions(out)
		}
		if category == "all" || category == "expressions" {
			if category == "all" {
				fmt.Fprintln(out)
			}
			printExpressions(out)
		}

		return nil
	},
}

func printFormats(w io.Writer) {
	exts := format.SupportedExtensions()
	fmt.Fprintln(w, "SUPPORTED FILE FORMATS")
	fmt.Fprintf(w, "  %s\n", strings.Join(exts, ", "))
	fmt.Fprintln(w, "  Example:")
	fmt.Fprintln(w, "    from:")
	fmt.Fprintln(w, "      - \"data/*.json\"")
	fmt.Fprintln(w, "      - \"data/*.yaml\"")
	fmt.Fprintln(w, "    to:")
	fmt.Fprintln(w, "      file: \"out/merged.json\"")
}

func printActions(w io.Writer) {
	fmt.Fprintln(w, "NATIVE PIPELINE ACTIONS")
	for _, name := range action.RegisteredNames() {
		doc, ok := nativeActionDocs[name]
		if !ok {
			fmt.Fprintf(w, "  - %s\n", name)
			continue
		}
		fmt.Fprintf(w, "  - %s: %s\n", name, doc.Summary)
		for _, line := range strings.Split(doc.Example, "\n") {
			fmt.Fprintf(w, "      %s\n", line)
		}
	}
	fmt.Fprintln(w, "  - <path/to/plugin.wasm>: Executes a custom WebAssembly transformation plugin")
}

func printExpressions(w io.Writer) {
	fmt.Fprintln(w, "EXPRESSION SYNTAX (expr)")
	fmt.Fprintln(w, "  Comparison : ==, !=, <, <=, >, >=")
	fmt.Fprintln(w, "  Logical    : &&, ||, !")
	fmt.Fprintln(w, "  Arithmetic : +, -, *, /, %")
	fmt.Fprintln(w, "  Membership : in, contains, startsWith, endsWith, matches")
	fmt.Fprintln(w, "  Examples   :")
	fmt.Fprintln(w, "    condition  : \"age != nil && age >= 18 && status in ['active', 'pending']\"")
	fmt.Fprintln(w, "    expression : \"first_name + ' ' + last_name\"")
}

func init() {
	rootCmd.AddCommand(listCmd)
}
