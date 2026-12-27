package format

import (
	"math"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestJSONLCodec(t *testing.T) {
	raw := []byte("{\"name\":\"Alice\",\"age\":30}\n\n{\"name\":\"Bob\",\"age\":25}\n")
	items, err := Parse(".jsonl", raw)
	if err != nil {
		t.Fatalf("unexpected JSONL parse error: %v", err)
	}
	if len(items) != 2 || items[0]["name"] != "Alice" || items[1]["name"] != "Bob" {
		t.Errorf("unexpected JSONL items: %+v", items)
	}

	out, err := Serialize(".ndjson", items)
	if err != nil {
		t.Fatalf("unexpected JSONL serialize error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 JSONL lines, got %d: %s", len(lines), string(out))
	}

	// Erreurs JSONL
	if _, err := Parse(".jsonl", []byte("{invalid}\n")); err == nil {
		t.Error("expected error on malformed JSONL line")
	}
	if _, err := Parse(".jsonl", []byte("null\n")); err == nil {
		t.Error("expected error on null JSONL line")
	}
	// Une ligne > 64 Ko déclenche scanner.Err() (bufio.Scanner: token too long)
	oversizedLine := []byte(`{"big":"` + strings.Repeat("x", 70*1024) + `"}`)
	if _, err := Parse(".jsonl", oversizedLine); err == nil || !strings.Contains(err.Error(), "JSONL scan error") {
		t.Errorf("expected JSONL scan error on oversized line, got: %v", err)
	}
	if _, err := Serialize(".jsonl", []store.Item{{"bad": math.NaN()}}); err == nil {
		t.Error("expected error when serializing non-JSON value")
	}
}
