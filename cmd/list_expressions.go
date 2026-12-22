package cmd

import (
	"fmt"
	"io"
	"strings"
)

func printExpressions(w io.Writer) {
	fmt.Fprintln(w, "EXPRESSION SYNTAX (expr)")
	fmt.Fprintln(w, "  Comparison : ==, !=, <, <=, >, >=")
	fmt.Fprintln(w, "  Logical    : &&, ||, !")
	fmt.Fprintln(w, "  Arithmetic : +, -, *, /, %")
	fmt.Fprintln(w, "  Membership : in, contains, startsWith, endsWith, matches")
	fmt.Fprintln(w, "  Examples   :")
	fmt.Fprintln(w, "    condition  : \"age != nil && age >= 18 && status in ['active', 'pending']\"")
	fmt.Fprintln(w, "    expression : \"first_name + ' ' + last_name\"")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Tip: Run '2g2g list expressions <operators|functions|examples>' for detailed syntax help.")
}

func printExpressionDetail(w io.Writer, rawTopic string) error {
	topic := strings.ToLower(strings.TrimSpace(rawTopic))

	switch topic {
	case "operators":
		fmt.Fprintln(w, "EXPRESSION OPERATORS (expr)")
		fmt.Fprintln(w, "  Comparison : ==, !=, <, <=, >, >=")
		fmt.Fprintln(w, "  Logical    : && (and), || (or), ! (not)")
		fmt.Fprintln(w, "  Arithmetic : + (add / string concat), -, *, /, % (modulo), ** (power)")
		fmt.Fprintln(w, "  Ternary    : condition ? value_if_true : value_if_false")
		fmt.Fprintln(w, "  Membership : in, not in")
		fmt.Fprintln(w, "  Strings    : contains, startsWith, endsWith, matches (regex)")
		fmt.Fprintln(w, "  Nil-safety : field != nil, field ?? 'fallback'")
		return nil

	case "functions":
		fmt.Fprintln(w, "EXPRESSION BUILT-IN FUNCTIONS (expr)")
		fmt.Fprintln(w, "  Strings    : trim(s), upper(s), lower(s), split(s, sep), replace(s, old, new), hasPrefix(s, p), hasSuffix(s, p)")
		fmt.Fprintln(w, "  Collections: len(arr_or_str), all(arr, predicate), any(arr, predicate), filter(arr, predicate), map(arr, expr)")
		fmt.Fprintln(w, "  Math       : abs(n), ceil(n), floor(n), round(n), min(a, b), max(a, b)")
		fmt.Fprintln(w, "  Types      : int(v), float(v), string(v), type(v)")
		fmt.Fprintln(w, "  Dates      : now(), date(str), duration(str)")
		return nil

	case "examples":
		fmt.Fprintln(w, "EXPRESSION EXAMPLES IN PIPELINES")
		fmt.Fprintln(w, "  # 1. Filter with nil check and array membership")
		fmt.Fprintln(w, "  - action: filter")
		fmt.Fprintln(w, "    params:")
		fmt.Fprintln(w, "      condition: \"age != nil && age >= 18 && role in ['admin', 'editor']\"")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "  # 2. Compute normalized email and conditional tier")
		fmt.Fprintln(w, "  - action: compute")
		fmt.Fprintln(w, "    params:")
		fmt.Fprintln(w, "      field: \"tier\"")
		fmt.Fprintln(w, "      expression: \"spent >= 1000 ? 'gold' : (spent >= 200 ? 'silver' : 'standard')\"")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "  # 3. Dynamic sort key")
		fmt.Fprintln(w, "  - action: sort")
		fmt.Fprintln(w, "    params:")
		fmt.Fprintln(w, "      expression: \"price * quantity\"")
		fmt.Fprintln(w, "      order: \"desc\"")
		return nil

	default:
		return &ExitError{
			Code: 2,
			Err:  fmt.Errorf("unknown expressions topic %q: expected 'operators', 'functions', or 'examples'", rawTopic),
		}
	}
}

func availableExpressionCompletions() []string {
	return []string{
		"operators\tComparison, logical, arithmetic, ternary, and membership operators",
		"functions\tBuilt-in string, math, collection, type, and date functions",
		"examples\tPractical YAML pipeline examples using expr",
	}
}
