package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestListExpressions(t *testing.T) {
	t.Run("printExpressions renders overview", func(t *testing.T) {
		var buf bytes.Buffer
		printExpressions(&buf)
		out := buf.String()
		for _, expected := range []string{"EXPRESSION SYNTAX (expr)", "Comparison", "Logical", "Arithmetic", "Membership"} {
			if !strings.Contains(out, expected) {
				t.Errorf("expected %q in expressions overview, got:\n%s", expected, out)
			}
		}
	})

	t.Run("printExpressionDetail renders valid topics", func(t *testing.T) {
		cases := map[string]string{
			"operators": "EXPRESSION OPERATORS (expr)",
			"FUNCTIONS": "EXPRESSION BUILT-IN FUNCTIONS (expr)",
			"examples":  "EXPRESSION EXAMPLES IN PIPELINES",
		}
		for topic, expectedHeader := range cases {
			var buf bytes.Buffer
			if err := printExpressionDetail(&buf, topic); err != nil {
				t.Fatalf("unexpected error for topic %q: %v", topic, err)
			}
			if !strings.Contains(buf.String(), expectedHeader) {
				t.Errorf("expected %q for topic %q, got:\n%s", expectedHeader, topic, buf.String())
			}
		}
	})

	t.Run("printExpressionDetail returns ExitError(2) on unknown topic", func(t *testing.T) {
		var buf bytes.Buffer
		err := printExpressionDetail(&buf, "unknown_topic")
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("availableExpressionCompletions returns 3 topics", func(t *testing.T) {
		completions := availableExpressionCompletions()
		if len(completions) != 3 {
			t.Errorf("expected 3 expression completions, got %v", completions)
		}
	})
}
