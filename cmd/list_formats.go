package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/format"
)

type formatDoc struct {
	Canonical  string
	Extensions []string
	Summary    string
	Details    []string
	Options    []string
	Example    string
}

var nativeFormatDocs = map[string]formatDoc{
	"csv": {
		Canonical:  "csv",
		Extensions: []string{".csv"},
		Summary:    "Comma-Separated Values tabular format with configurable delimiter",
		Details: []string{
			"Input (from): First row is parsed as column headers; all cell values are initially read as strings (use 'coerce' for numeric/boolean typing).",
			"Output (to): Header keys are sorted deterministically; nested maps/slices are serialized compactly.",
		},
		Options: []string{
			"from: { files: [\"data/*.csv\"], delimiter: \";\" }  # Custom input delimiter (default: \",\")",
			"to: { file: \"out/export.csv\", delimiter: \";\" }    # Custom output delimiter (default: \",\")",
		},
		Example: `from:
  files: ["data/sales_*.csv"]
  delimiter: ";"
to:
  file: "out/sales_clean.csv"
  delimiter: ","`,
	},
	"tsv": {
		Canonical:  "tsv",
		Extensions: []string{".tsv"},
		Summary:    "Tab-Separated Values tabular format (\\t delimiter)",
		Details: []string{
			"Input (from): Uses '\\t' (tabulation) as field separator by default; first row defines field names.",
			"Output (to): Produces tab-delimited rows with deterministic column ordering.",
		},
		Options: []string{
			"Supports custom 'delimiter' override on 'from' and 'to' if needed.",
		},
		Example: `from:
  - "data/export_*.tsv"
to:
  file: "out/merged.tsv"`,
	},
	"ini": {
		Canonical:  "ini",
		Extensions: []string{".ini"},
		Summary:    "INI configuration format supporting global keys and [section] blocks",
		Details: []string{
			"Input (from): Parses an INI file into a structured item where each [section] becomes a nested object and root keys live at top level.",
			"Output (to): Serializes top-level scalars first, followed by [section] blocks for nested objects.",
		},
		Example: `from:
  - "configs/*.ini"
to:
  file: "out/combined.ini"`,
	},
	"json": {
		Canonical:  "json",
		Extensions: []string{".json"},
		Summary:    "Standard JavaScript Object Notation (single object or array of objects)",
		Details: []string{
			"Input (from): Accepts both a root JSON array ([{...}, {...}]) and a single root JSON object ({...}), normalizing both into items.",
			"Output (to): Writes a pretty-printed JSON array ([...]). With 'to.template' (without {{ range }}), fragments are automatically assembled into a valid JSON array.",
		},
		Example: `from:
  - "data/users_*.json"
to:
  file: "out/users.json"`,
	},
	"jsonl": {
		Canonical:  "jsonl",
		Extensions: []string{".jsonl", ".ndjson"},
		Summary:    "JSON Lines / Newline-Delimited JSON (one JSON object per line)",
		Details: []string{
			"Input (from): Reads one JSON object per non-empty line; ideal for logs, event streams, and dead-letter files.",
			"Output (to): Writes one compact JSON object per line (UTF-8, trailing newline).",
			"Aliases: '.jsonl' and '.ndjson' use the exact same codec.",
		},
		Example: `from:
  - "logs/events_*.jsonl"
  - "logs/archive_*.ndjson"
to:
  file: "out/events.jsonl"`,
	},
	"toml": {
		Canonical:  "toml",
		Extensions: []string{".toml"},
		Summary:    "Tom's Obvious Minimal Language configuration format",
		Details: []string{
			"Input (from): Parses a TOML document into an item; if a root 'items' array table ([[items]]) is present, its elements are extracted.",
			"Output (to): Serializes a single item directly as root TOML tables/keys, or wraps multiple items under [[items]].",
		},
		Example: `from:
  - "services/*.toml"
to:
  file: "out/inventory.toml"`,
	},
	"xml": {
		Canonical:  "xml",
		Extensions: []string{".xml"},
		Summary:    "Extensible Markup Language document format",
		Details: []string{
			"Input (from): Unwraps the root element and extracts repeated child elements into items (or treats a single record root as one item).",
			"Output (to): Wraps serialized items inside a clean XML root/item hierarchy.",
		},
		Example: `from:
  - "feeds/catalog_*.xml"
to:
  file: "out/catalog.xml"`,
	},
	"yaml": {
		Canonical:  "yaml",
		Extensions: []string{".yaml", ".yml"},
		Summary:    "YAML Ain't Markup Language (single mapping or sequence of mappings)",
		Details: []string{
			"Input (from): Accepts both a YAML list (- id: 1) and a single YAML mapping (id: 1), normalizing both into items.",
			"Output (to): Serializes the collection as a clean YAML sequence.",
			"Aliases: '.yaml' and '.yml' use the exact same codec.",
		},
		Example: `from:
  - "manifests/*.yaml"
  - "manifests/*.yml"
to:
  file: "out/merged.yaml"`,
	},
}

// formatAliases résout n'importe quelle extension/alias (avec ou sans '.') vers la clé canonique.
var formatAliases = map[string]string{
	"csv":    "csv",
	"tsv":    "tsv",
	"ini":    "ini",
	"json":   "json",
	"jsonl":  "jsonl",
	"ndjson": "jsonl",
	"toml":   "toml",
	"xml":    "xml",
	"yaml":   "yaml",
	"yml":    "yaml",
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
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Tip: Run '2g2g list formats <ext>' (e.g. '2g2g list formats toml') for format behavior and options.")
}

func printFormatDetail(w io.Writer, rawExt string) error {
	normalized := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(rawExt), "."))
	canonical, ok := formatAliases[normalized]
	if !ok {
		// Vérifie si une extension personnalisée a été enregistrée dans format.SupportedExtensions()
		for _, ext := range format.SupportedExtensions() {
			if strings.TrimPrefix(strings.ToLower(ext), ".") == normalized {
				fmt.Fprintf(w, "FORMAT: %s\n", ext)
				fmt.Fprintln(w, "  Registered file format (no extended documentation available).")
				return nil
			}
		}
		return &ExitError{
			Code: 2,
			Err:  fmt.Errorf("unknown format %q: supported formats are %s", rawExt, strings.Join(format.SupportedExtensions(), ", ")),
		}
	}

	doc := nativeFormatDocs[canonical]
	fmt.Fprintf(w, "FORMAT: %s (%s)\n", doc.Canonical, strings.Join(doc.Extensions, ", "))
	fmt.Fprintf(w, "  %s\n\n", doc.Summary)

	fmt.Fprintln(w, "BEHAVIOR")
	for _, detail := range doc.Details {
		fmt.Fprintf(w, "  - %s\n", detail)
	}

	if len(doc.Options) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "CONFIGURATION OPTIONS")
		for _, opt := range doc.Options {
			fmt.Fprintf(w, "  - %s\n", opt)
		}
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "EXAMPLE")
	printIndentedBlock(w, doc.Example, "  ")

	return nil
}

func availableFormatCompletions() []string {
	keys := make([]string, 0, len(nativeFormatDocs))
	for k := range nativeFormatDocs {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		doc := nativeFormatDocs[k]
		out = append(out, fmt.Sprintf("%s\t%s (%s)", doc.Canonical, doc.Summary, strings.Join(doc.Extensions, ", ")))
	}
	return out
}
