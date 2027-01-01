package format

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestINICodecParseAndSerialize(t *testing.T) {
	// 1. Parsing d'un fichier INI avec clés globales, commentaires et sections
	rawINI := `
# Global config
app_name = "2g2g"
env = 'prod'

[database]
; PostgreSQL settings
host = localhost
port = 5432
`
	items, err := Parse(".ini", []byte(rawINI))
	if err != nil {
		t.Fatalf("unexpected INI parse error: %v", err)
	}

	expected := []store.Item{
		{
			"app_name": "2g2g",
			"env":      "prod",
			"database": map[string]any{
				"host": "localhost",
				"port": "5432",
			},
		},
	}
	if !reflect.DeepEqual(items, expected) {
		t.Errorf("INI parse mismatch:\ngot:  %+v\nwant: %+v", items, expected)
	}

	// 2. Sérialisation d'un item unique (clés scalaires + sections store.Item et map[string]any)
	singleItem := []store.Item{
		{
			"env":     "prod",
			"missing": nil,
			"server": store.Item{
				"host":  "0.0.0.0",
				"empty": nil,
			},
		},
	}
	outSingle, err := Serialize(".ini", singleItem)
	if err != nil {
		t.Fatalf("unexpected INI single serialize error: %v", err)
	}
	expectedSingle := "env = prod\nmissing =\n\n[server]\nempty =\nhost = 0.0.0.0\n"
	if string(outSingle) != expectedSingle {
		t.Errorf("INI single serialize mismatch:\ngot:\n%s\nwant:\n%s", string(outSingle), expectedSingle)
	}

	// 3. Sérialisation multi-items ([item_0], [item_1.meta])
	multiItems := []store.Item{
		{"name": "Alice"},
		{"name": "Bob", "meta": map[string]any{"role": "admin"}},
	}
	outMulti, err := Serialize(".ini", multiItems)
	if err != nil {
		t.Fatalf("unexpected INI multi serialize error: %v", err)
	}
	expectedMulti := "[item_0]\nname = Alice\n\n[item_1]\nname = Bob\n\n[item_1.meta]\nrole = admin\n"
	if string(outMulti) != expectedMulti {
		t.Errorf("INI multi serialize mismatch:\ngot:\n%s\nwant:\n%s", string(outMulti), expectedMulti)
	}

	// 4. Cas limites : fichier vide / commentaires seuls et collection vide
	emptyItems, err := Parse(".ini", []byte("# only comments\n; nothing here\n"))
	if err != nil || len(emptyItems) != 0 {
		t.Errorf("expected empty slice for comment-only INI, got: err=%v items=%+v", err, emptyItems)
	}

	emptyOut, err := Serialize(".ini", nil)
	if err != nil || len(emptyOut) != 0 {
		t.Errorf("expected empty bytes for nil INI serialize, got: err=%v out=%q", err, string(emptyOut))
	}
}

func TestINICodecErrors(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantInErr string
	}{
		{
			name:      "unclosed section header",
			raw:       "[database\nhost = localhost\n",
			wantInErr: "unclosed section header",
		},
		{
			name:      "empty section name",
			raw:       "[   ]\nhost = localhost\n",
			wantInErr: "empty section name",
		},
		{
			name:      "missing equals separator",
			raw:       "invalid_line_without_equals\n",
			wantInErr: "expected 'key = value'",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(".ini", []byte(tc.raw))
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("expected error containing %q, got: %v", tc.wantInErr, err)
			}
		})
	}
}
