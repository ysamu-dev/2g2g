package action

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestSummarizeGroupByAndGlobal(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"dept": "IT", "role": "dev", "salary": 50000, "bonus": int64(5000)},
		{"dept": "IT", "role": "dev", "salary": 70000.0, "bonus": nil},
		{"dept": "HR", "role": "lead", "salary": "45000", "bonus": 3000},
		{"dept": nil, "role": "intern", "salary": nil, "bonus": nil},
	}

	// 1. Regroupement multi-colonnes ('by' en []string) avec toutes les agrégations
	res, err := Execute(ctx, "summarize", items, map[string]any{
		"by": []string{"dept", "role"},
		"aggregations": map[string]any{
			"total_rows":  "count()",
			"bonus_count": "count(bonus)",
			"total_sal":   "sum(salary)",
			"avg_sal":     "avg(salary)",
			"min_sal":     "min(salary)",
			"max_sal":     "max(salary)",
			"avg_bonus":   "avg(bonus)",
			"min_bonus":   "min(bonus)",
			"max_bonus":   "max(bonus)",
		},
	})
	if err != nil {
		t.Fatalf("unexpected summarize error: %v", err)
	}

	expected := []store.Item{
		{
			"dept":        "IT",
			"role":        "dev",
			"total_rows":  int64(2),
			"bonus_count": int64(1),
			"total_sal":   120000.0,
			"avg_sal":     60000.0,
			"min_sal":     50000.0,
			"max_sal":     70000.0,
			"avg_bonus":   5000.0,
			"min_bonus":   5000.0,
			"max_bonus":   5000.0,
		},
		{
			"dept":        "HR",
			"role":        "lead",
			"total_rows":  int64(1),
			"bonus_count": int64(1),
			"total_sal":   45000.0,
			"avg_sal":     45000.0,
			"min_sal":     45000.0,
			"max_sal":     45000.0,
			"avg_bonus":   3000.0,
			"min_bonus":   3000.0,
			"max_bonus":   3000.0,
		},
		{
			"dept":        nil,
			"role":        "intern",
			"total_rows":  int64(1),
			"bonus_count": int64(0),
			"total_sal":   0.0,
			"avg_sal":     nil,
			"min_sal":     nil,
			"max_sal":     nil,
			"avg_bonus":   nil,
			"min_bonus":   nil,
			"max_bonus":   nil,
		},
	}
	if !reflect.DeepEqual(res, expected) {
		t.Errorf("summarize mismatch:\ngot:  %+v\nwant: %+v", res, expected)
	}

	// 2. Agrégation globale sans 'by' + regroupement via 'by' chaîne simple
	globalRes, err := Execute(ctx, "summarize", items[:3], map[string]any{
		"aggregations": map[string]any{
			"count": "count()",
			"sum":   "sum(salary)",
		},
	})
	if err != nil {
		t.Fatalf("unexpected global summarize error: %v", err)
	}
	if len(globalRes) != 1 || globalRes[0]["count"] != int64(3) || globalRes[0]["sum"] != 165000.0 {
		t.Errorf("unexpected global summarize result: %+v", globalRes)
	}

	singleByRes, err := Execute(ctx, "summarize", items[:3], map[string]any{
		"by": "dept",
		"aggregations": map[string]any{
			"count": "count()",
		},
	})
	if err != nil || len(singleByRes) != 2 {
		t.Errorf("unexpected single-string 'by' result: err=%v res=%+v", err, singleByRes)
	}

	// 3. Collection vide -> retourne []store.Item{}
	emptyRes, err := Execute(ctx, "summarize", []store.Item{}, map[string]any{
		"aggregations": map[string]any{"count": "count()"},
	})
	if err != nil || len(emptyRes) != 0 {
		t.Errorf("expected empty slice for empty input, got: err=%v res=%+v", err, emptyRes)
	}
}

func TestSummarizeErrors(t *testing.T) {
	ctx := context.Background()
	sample := []store.Item{{"dept": "IT", "salary": "invalid"}}

	tests := []struct {
		name      string
		items     []store.Item
		params    map[string]any
		wantInErr string
	}{
		{
			name:      "missing aggregations parameter",
			items:     sample,
			params:    map[string]any{},
			wantInErr: "'aggregations' parameter is required",
		},
		{
			name:      "empty aggregations map",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{}},
			wantInErr: "'aggregations' parameter is required",
		},
		{
			name:      "empty string 'by'",
			items:     sample,
			params:    map[string]any{"by": "", "aggregations": map[string]any{"c": "count()"}},
			wantInErr: "'by' must not be empty",
		},
		{
			name:      "invalid 'by' type",
			items:     sample,
			params:    map[string]any{"by": 123, "aggregations": map[string]any{"c": "count()"}},
			wantInErr: "'by' must be a non-empty string or list of strings",
		},
		{
			name:      "non-string aggregation formula",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{"c": 42}},
			wantInErr: "must be a non-empty string",
		},
		{
			name:      "malformed aggregation syntax",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{"c": "sum_salary"}},
			wantInErr: "invalid aggregation syntax",
		},
		{
			name:      "missing field in sum()",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{"c": "sum()"}},
			wantInErr: "'sum()' requires a source field",
		},
		{
			name:      "unsupported aggregation function",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{"c": "median(salary)"}},
			wantInErr: "unsupported aggregation function",
		},
		{
			name:      "non-numeric string value in sum",
			items:     sample,
			params:    map[string]any{"aggregations": map[string]any{"total": "sum(salary)"}},
			wantInErr: `cannot aggregate non-numeric value "invalid"`,
		},
		{
			name:      "non-numeric slice value in min",
			items:     []store.Item{{"salary": []int{1, 2}}},
			params:    map[string]any{"aggregations": map[string]any{"m": "min(salary)"}},
			wantInErr: "cannot aggregate non-numeric value",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Execute(ctx, "summarize", tc.items, tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("expected error containing %q, got: %v", tc.wantInErr, err)
			}
		})
	}
}
