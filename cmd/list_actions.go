package cmd

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/ysamu-dev/2g2g/v2/internal/engine/action"
)

type actionParamDoc struct {
	Name        string
	Type        string
	Required    bool
	Default     string
	Description string
}

type actionExampleDoc struct {
	Title string
	YAML  string
}

type actionDoc struct {
	Name        string
	Summary     string
	Description string
	Params      []actionParamDoc
	Notes       []string
	Examples    []actionExampleDoc
}

var nativeActionDocs = map[string]actionDoc{
	"coerce": {
		Name:        "coerce",
		Summary:     "Converts specified 'fields' to target types ('int', 'float', 'bool', 'string')",
		Description: "Casts existing field values to explicit scalar types. Essential after reading untyped formats such as CSV, TSV, or INI before running numeric comparisons or aggregations.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "map[string]string", Required: true, Default: "—", Description: "Mapping of field names to target types: 'int', 'float', 'bool', or 'string'."},
		},
		Notes: []string{
			"Missing or nil fields are left untouched.",
			"In 'strict' mode, unparseable values abort execution; in 'tolerant' mode, the item is skipped/logged.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Convert CSV text columns to numbers and booleans",
				YAML: `- action: coerce
  params:
    fields:
      age: "int"
      price: "float"
      active: "bool"`,
			},
		},
	},
	"compute": {
		Name:        "compute",
		Summary:     "Evaluates a dynamic expression and assigns the result to a field",
		Description: "Evaluates an 'expr' formula against each item and writes the result into 'field' (creating it if absent, or overwriting it if it already exists).",
		Params: []actionParamDoc{
			{Name: "field", Type: "string", Required: true, Default: "—", Description: "Target field name to create or overwrite."},
			{Name: "expression", Type: "string (expr)", Required: true, Default: "—", Description: "Formula evaluated per item (arithmetic, strings, ternaries, built-in helpers)."},
		},
		Notes: []string{
			"Expressions are compiled once to bytecode before processing items.",
			"Use conditional ternaries (cond ? a : b) to handle nil or fallback values.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Calculate VAT-included price",
				YAML: `- action: compute
  params:
    field: "total_ttc"
    expression: "price * 1.2"`,
			},
			{
				Title: "Concatenate strings with conditional fallback",
				YAML: `- action: compute
  params:
    field: "display_name"
    expression: "first_name != nil ? upper(last_name) + ' ' + first_name : email"`,
			},
		},
	},
	"dedup": {
		Name:        "dedup",
		Summary:     "Removes duplicate items based on 'field' or 'fields' (keep: first|last)",
		Description: "Deduplicates the collection using either a single key ('field') or a composite key ('fields'), preserving relative order.",
		Params: []actionParamDoc{
			{Name: "field", Type: "string", Required: false, Default: "—", Description: "Single field name used as uniqueness key (mutually exclusive with 'fields')."},
			{Name: "fields", Type: "[]string", Required: false, Default: "—", Description: "List of field names forming a composite uniqueness key."},
			{Name: "keep", Type: "string", Required: false, Default: "\"first\"", Description: "Which occurrence to retain when duplicates are found: 'first' or 'last'."},
		},
		Notes: []string{
			"Either 'field' or 'fields' must be provided.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Keep the most recent record per email",
				YAML: `- action: dedup
  params:
    field: "email"
    keep: "last"`,
			},
			{
				Title: "Deduplicate on a composite key",
				YAML: `- action: dedup
  params:
    fields: ["tenant_id", "user_id"]
    keep: "first"`,
			},
		},
	},
	"fill": {
		Name:        "fill",
		Summary:     "Fills missing, null, or empty string fields with default values from 'fields'",
		Description: "Populates default values whenever a target field is absent, nil, or an empty string (\"\"). Existing non-empty values (including 0 and false) are preserved.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "map[string]any", Required: true, Default: "—", Description: "Map of field names to default scalar/structured values."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Assign default role, country, and quota",
				YAML: `- action: fill
  params:
    fields:
      role: "guest"
      country: "FR"
      retries: 3`,
			},
		},
	},
	"filter": {
		Name:        "filter",
		Summary:     "Keeps only items matching a boolean condition",
		Description: "Evaluates a boolean 'expr' expression on each item and retains only items where the expression evaluates to true.",
		Params: []actionParamDoc{
			{Name: "condition", Type: "string (expr)", Required: true, Default: "—", Description: "Boolean expression evaluated per item (must return true or false)."},
		},
		Notes: []string{
			"Guard nullable fields explicitly (e.g. 'age != nil && age >= 18') to avoid type errors in strict mode.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Filter active adult users",
				YAML: `- action: filter
  params:
    condition: "age != nil && age >= 18 && active == true"`,
			},
			{
				Title: "Filter using string helpers and membership",
				YAML: `- action: filter
  params:
    condition: "endsWith(email, '@company.com') && role in ['admin', 'ops']"`,
			},
		},
	},
	"flatten": {
		Name:        "flatten",
		Summary:     "Flattens nested objects into single-level keys using 'separator' (default '.')",
		Description: "Recursively expands nested maps/objects into top-level keys joined by 'separator'. Useful before exporting nested JSON/YAML data to flat formats like CSV or TSV.",
		Params: []actionParamDoc{
			{Name: "separator", Type: "string", Required: false, Default: "\".\"", Description: "Delimiter inserted between parent and child key names."},
			{Name: "fields", Type: "[]string", Required: false, Default: "all fields", Description: "Optional whitelist of root fields to flatten; other nested fields remain intact."},
			{Name: "max_depth", Type: "int", Required: false, Default: "unlimited", Description: "Maximum nesting depth to flatten (1 = one level down)."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Flatten all nested objects with underscores for CSV export",
				YAML: `- action: flatten
  params:
    separator: "_"`,
			},
			{
				Title: "Flatten only the 'address' object up to 1 level",
				YAML: `- action: flatten
  params:
    fields: ["address"]
    separator: "."
    max_depth: 1`,
			},
		},
	},
	"hash": {
		Name:        "hash",
		Summary:     "Pseudonymizes sensitive 'fields' using a cryptographic digest ('sha256', 'sha512', 'sha1') and optional 'salt'",
		Description: "Replaces field values with their hexadecimal cryptographic hash digest for GDPR pseudonymization or deterministic anonymized joins.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "[]string", Required: true, Default: "—", Description: "List of field names to hash."},
			{Name: "algorithm", Type: "string", Required: false, Default: "\"sha256\"", Description: "Hash algorithm: 'sha256', 'sha512', or 'sha1'."},
			{Name: "salt", Type: "string", Required: false, Default: "\"\"", Description: "Optional secret salt prepended/appended before hashing (supports ${ENV_VAR})."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Pseudonymize user identifiers with SHA-256 and an environment salt",
				YAML: `- action: hash
  params:
    fields: ["email", "phone"]
    algorithm: "sha256"
    salt: "${HASH_SALT}"`,
			},
		},
	},
	"lookup": {
		Name:        "lookup",
		Summary:     "Enriches items by joining with an external file/glob ('from') on 'local=foreign' key ('on')",
		Description: "Performs a left join against one or more external reference files (any supported format). Matching records are either merged at root level or nested under 'as'.",
		Params: []actionParamDoc{
			{Name: "from", Type: "string | []string", Required: true, Default: "—", Description: "File path or glob pattern (e.g. 'data/clients_*.csv') of the external lookup source."},
			{Name: "on", Type: "string", Required: true, Default: "—", Description: "Join condition formatted as 'local_field=foreign_field'."},
			{Name: "as", Type: "string", Required: false, Default: "—", Description: "Target field name to nest the matched object. If omitted, foreign keys are merged directly into the item."},
			{Name: "delimiter", Type: "string", Required: false, Default: "\",\"", Description: "Custom CSV delimiter when reading delimited lookup files."},
		},
		Notes: []string{
			"If no external record matches, the item is kept (left-join semantics).",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Nest matched client record under 'client'",
				YAML: `- action: lookup
  params:
    from: "data/clients.csv"
    on: "client_id=id"
    as: "client"`,
			},
			{
				Title: "Merge external country metadata directly into each item",
				YAML: `- action: lookup
  params:
    from: "ref/countries_*.json"
    on: "country_code=code"`,
			},
		},
	},
	"mask": {
		Name:        "mask",
		Summary:     "Masks sensitive 'fields' with a fixed 'replacement' or partial 'keep_last' characters",
		Description: "Redacts confidential string fields either completely with 'replacement' or partially while keeping the last N characters visible.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "[]string", Required: true, Default: "—", Description: "List of field names to mask."},
			{Name: "replacement", Type: "string", Required: false, Default: "\"***\"", Description: "Masking string used to replace hidden characters."},
			{Name: "keep_last", Type: "int", Required: false, Default: "0", Description: "Number of trailing characters to preserve unmasked (e.g. 4 for IBAN/card digits)."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Completely redact passwords and tokens",
				YAML:  "- action: mask\n  params:\n    fields: [\"password\", \"api_token\"]\n    replacement: \"[REDACTED]\"",
			},
			{
				Title: "Keep the last 4 characters of IBAN and phone numbers",
				YAML:  "- action: mask\n  params:\n    fields: [\"iban\", \"phone\"]\n    replacement: \"*\"\n    keep_last: 4",
			},
		},
	},
	"omit": {
		Name:        "omit",
		Summary:     "Removes the specified list of 'fields' from each item",
		Description: "Deletes unwanted or temporary fields from every item while keeping all remaining keys intact.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "[]string", Required: true, Default: "—", Description: "List of field names to remove."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Strip internal fields before export",
				YAML:  "- action: omit\n  params:\n    fields: [\"_internal_id\", \"password_hash\", \"raw_payload\"]",
			},
		},
	},
	"pick": {
		Name:        "pick",
		Summary:     "Keeps only the specified list of 'fields' on each item",
		Description: "Projects each item onto an explicit whitelist of fields, discarding everything else and enforcing a clean output schema.",
		Params: []actionParamDoc{
			{Name: "fields", Type: "[]string", Required: true, Default: "—", Description: "List of field names to retain."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Select only public user columns",
				YAML:  "- action: pick\n  params:\n    fields: [\"id\", \"full_name\", \"email\", \"created_at\"]",
			},
		},
	},
	"rename": {
		Name:        "rename",
		Summary:     "Renames item keys according to 'mapping' (old -> new)",
		Description: "Renames fields on each item using an 'old_key: new_key' dictionary. Keys not present on an item are safely ignored.",
		Params: []actionParamDoc{
			{Name: "mapping", Type: "map[string]string", Required: true, Default: "—", Description: "Dictionary mapping existing field names to their new names."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Translate English headers to French",
				YAML:  "- action: rename\n  params:\n    mapping:\n      first_name: \"prenom\"\n      last_name: \"nom\"\n      created_at: \"date_creation\"",
			},
		},
	},
	"sort": {
		Name:        "sort",
		Summary:     "Sorts items by 'field', dynamic 'expression', or multi-column 'by' (e.g. [\"name:asc\", \"age:desc\"])",
		Description: "Orders the collection using one of three mutually exclusive modes: a single 'field', a computed 'expression', or a multi-column 'by' list.",
		Params: []actionParamDoc{
			{Name: "field", Type: "string", Required: false, Default: "—", Description: "Single field name to sort by (paired with 'order')."},
			{Name: "expression", Type: "string (expr)", Required: false, Default: "—", Description: "Dynamic formula whose return value is used as sort key (paired with 'order')."},
			{Name: "by", Type: "[]string", Required: false, Default: "—", Description: "Ordered list of sort criteria formatted as 'field' or 'field:asc|desc'."},
			{Name: "order", Type: "string", Required: false, Default: "\"asc\"", Description: "Sort direction for 'field' or 'expression' mode: 'asc' or 'desc'."},
		},
		Notes: []string{
			"Exactly one of 'field', 'expression', or 'by' must be specified.",
			"Supports natural comparison of numbers, strings, booleans, and nil values.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "1. Simple single-field sort",
				YAML:  "- action: sort\n  params:\n    field: \"created_at\"\n    order: \"desc\"",
			},
			{
				Title: "2. Multi-column sort with mixed directions",
				YAML:  "- action: sort\n  params:\n    by:\n      - \"department:asc\"\n      - \"salary:desc\"\n      - \"last_name:asc\"",
			},
			{
				Title: "3. Dynamic expression sort (e.g. by computed margin)",
				YAML:  "- action: sort\n  params:\n    expression: \"revenue - cost\"\n    order: \"desc\"",
			},
		},
	},
	"summarize": {
		Name:        "summarize",
		Summary:     "Groups items by 'by' fields and computes 'aggregations' (count, sum, avg, min, max)",
		Description: "Performs SQL-like GROUP BY aggregations across the collection, reducing each group into a summary item.",
		Params: []actionParamDoc{
			{Name: "by", Type: "[]string", Required: false, Default: "[] (global)", Description: "Fields to group by. If omitted, aggregates the entire dataset into a single summary item."},
			{Name: "aggregations", Type: "map[string]string", Required: true, Default: "—", Description: "Output field -> aggregation formula: count(), sum(f), avg(f), min(f), max(f)."},
		},
		Examples: []actionExampleDoc{
			{
				Title: "Group sales by country and category",
				YAML:  "- action: summarize\n  params:\n    by: [\"country\", \"category\"]\n    aggregations:\n      orders_count: \"count()\"\n      total_revenue: \"sum(amount)\"\n      avg_basket: \"avg(amount)\"\n      max_order: \"max(amount)\"",
			},
			{
				Title: "Global summary across all items (no 'by' key)",
				YAML:  "- action: summarize\n  params:\n    aggregations:\n      total_users: \"count()\"\n      min_age: \"min(age)\"\n      max_age: \"max(age)\"",
			},
		},
	},
	"unwind": {
		Name:        "unwind",
		Summary:     "Expands an array 'field' into one item per element (with optional 'as' target field)",
		Description: "Deconstructs an array field from each item to output one copy of the item per array element (similar to MongoDB $unwind / UNNEST).",
		Params: []actionParamDoc{
			{Name: "field", Type: "string", Required: true, Default: "—", Description: "Name of the array/slice field to expand."},
			{Name: "as", Type: "string", Required: false, Default: "same as 'field'", Description: "Target field name for each unwound element (replaces 'field' in-place if omitted)."},
		},
		Notes: []string{
			"Items where 'field' is nil or an empty array are skipped.",
		},
		Examples: []actionExampleDoc{
			{
				Title: "Explode a 'tags' list into individual rows",
				YAML:  "- action: unwind\n  params:\n    field: \"tags\"\n    as: \"tag\"",
			},
		},
	},
}

var wasmActionDoc = actionDoc{
	Name:        "wasm",
	Summary:     "Executes a custom WebAssembly transformation plugin (.wasm via Extism)",
	Description: "Loads and executes a sandboxed WebAssembly module (compiled from Go/TinyGo, Rust, JS/TS, Python, C, or Zig) with no host filesystem or network access.",
	Params: []actionParamDoc{
		{Name: "<custom>", Type: "any (JSON)", Required: false, Default: "—", Description: "Any keys under 'params' are serialized as JSON and passed to the plugin alongside 'data'."},
	},
	Notes: []string{
		"Triggered automatically whenever 'action' ends with '.wasm' (e.g. './plugins/custom.wasm').",
		"Plugin input envelope: {\"data\": [...], \"params\": {...}} -> expected output: [...] JSON array.",
	},
	Examples: []actionExampleDoc{
		{
			Title: "Run a custom WebAssembly plugin with arbitrary parameters",
			YAML:  "- action: \"./examples/plugins/mask.wasm\"\n  params:\n    fields: [\"email\", \"role\"]\n    replacement: \"[CONFIDENTIAL]\"",
		},
	},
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
		if len(doc.Examples) > 0 {
			printIndentedBlock(w, doc.Examples[0].YAML, "      ")
		}
	}
	fmt.Fprintln(w, "  - <path/to/plugin.wasm>: Executes a custom WebAssembly transformation plugin")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Tip: Run '2g2g list actions <name>' for full parameters, notes, and multiple examples.")
}

func printActionDetail(w io.Writer, rawName string) error {
	name := strings.ToLower(strings.TrimSpace(rawName))

	var doc actionDoc
	var found bool

	if name == "wasm" || strings.HasSuffix(name, ".wasm") {
		doc = wasmActionDoc
		found = true
	} else {
		doc, found = nativeActionDocs[name]
		if !found {
			for _, registered := range action.RegisteredNames() {
				if strings.EqualFold(registered, name) {
					fmt.Fprintf(w, "ACTION: %s\n", registered)
					fmt.Fprintln(w, "  Registered custom action (no extended documentation available).")
					return nil
				}
			}
		}
	}

	if !found {
		available := append(action.RegisteredNames(), "wasm")
		return &ExitError{
			Code: 2,
			Err:  fmt.Errorf("unknown action %q: available actions are %s", rawName, strings.Join(available, ", ")),
		}
	}

	fmt.Fprintf(w, "ACTION: %s\n", doc.Name)
	fmt.Fprintf(w, "  %s\n\n", doc.Description)

	fmt.Fprintln(w, "PARAMETERS")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  NAME\tTYPE\tREQUIRED\tDEFAULT\tDESCRIPTION")
	for _, p := range doc.Params {
		req := "no"
		if p.Required {
			req = "yes"
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\n", p.Name, p.Type, req, p.Default, p.Description)
	}
	_ = tw.Flush()

	if len(doc.Notes) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "NOTES")
		for _, note := range doc.Notes {
			fmt.Fprintf(w, "  - %s\n", note)
		}
	}

	if len(doc.Examples) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "EXAMPLES")
		for i, ex := range doc.Examples {
			if i > 0 {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "  # %s\n", ex.Title)
			printIndentedBlock(w, ex.YAML, "  ")
		}
	}
	return nil
}
func availableActionCompletions() []string {
	names := action.RegisteredNames()
	out := make([]string, 0, len(names)+1)
	for _, name := range names {
		if doc, ok := nativeActionDocs[name]; ok {
			out = append(out, fmt.Sprintf("%s\t%s", name, doc.Summary))
		} else {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	out = append(out, fmt.Sprintf("wasm\t%s", wasmActionDoc.Summary))
	return out
}
