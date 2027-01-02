package format

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestRegistryCoreAndStreamingHelpers(t *testing.T) {
	// 1. Extensions supportées et Ext()
	if !IsSupported(".json") || !IsSupported(".JSONL") || IsSupported(".unknown_ext") {
		t.Error("unexpected IsSupported behavior")
	}
	if got := Ext("dir/data.jsonl"); got != ".jsonl" {
		t.Errorf("expected .jsonl, got %q", got)
	}
	exts := SupportedExtensions()
	if len(exts) == 0 {
		t.Error("expected non-empty SupportedExtensions")
	}

	// 2. CanParseStream & CanSerializeStream
	if !CanParseStream(".json", "") || !CanParseStream(".jsonl", "") {
		t.Error("expected .json and .jsonl to support streaming parse")
	}
	if CanParseStream(".json", ";") || CanParseStream(".yaml", "") || CanParseStream(".unknown", "") {
		t.Error("unexpected CanParseStream=true for delimited, non-streaming, or unknown format")
	}

	if !CanSerializeStream(".json", "") || !CanSerializeStream(".ndjson", "") {
		t.Error("expected .json and .ndjson to support streaming serialize")
	}
	if CanSerializeStream(".json", ";") || CanSerializeStream(".yaml", "") || CanSerializeStream(".unknown", "") {
		t.Error("unexpected CanSerializeStream=true for delimited, non-streaming, or unknown format")
	}

	// 3. Erreurs ParseStream & SerializeStream sur formats non supportés ou non streamables
	if err := ParseStream(".unknown", strings.NewReader(""), func(store.Item) error { return nil }); err == nil {
		t.Error("expected ParseStream error for unknown format")
	}
	if err := ParseStream(".yaml", strings.NewReader("- a: 1\n"), func(store.Item) error { return nil }); err == nil {
		t.Error("expected ParseStream error for non-streaming format .yaml")
	}

	if err := SerializeStream(".unknown", &bytes.Buffer{}, func(func(store.Item) error) error { return nil }); err == nil {
		t.Error("expected SerializeStream error for unknown format")
	}
	if err := SerializeStream(".yaml", &bytes.Buffer{}, func(func(store.Item) error) error { return nil }); err == nil {
		t.Error("expected SerializeStream error for non-streaming format .yaml")
	}

	// 4. ParseWithDelimiter & SerializeWithDelimiter (nominal + erreurs)
	if _, err := ParseWithDelimiter(".unknown", []byte("a"), ";"); err == nil {
		t.Error("expected ParseWithDelimiter error for unknown format")
	}
	if _, err := SerializeWithDelimiter(".unknown", nil, ";"); err == nil {
		t.Error("expected SerializeWithDelimiter error for unknown format")
	}

	csvParsed, err := ParseWithDelimiter(".csv", []byte("a;b\n1;2\n"), ";")
	if err != nil || len(csvParsed) != 1 || csvParsed[0]["a"] != "1" {
		t.Fatalf("ParseWithDelimiter CSV failed: items=%+v err=%v", csvParsed, err)
	}
	csvOut, err := SerializeWithDelimiter(".csv", csvParsed, "|")
	if err != nil || string(csvOut) != "a|b\n1|2\n" {
		t.Fatalf("SerializeWithDelimiter CSV failed: out=%q err=%v", string(csvOut), err)
	}
}

func TestUnregister(t *testing.T) {
	dummy := NewWasmCodec("dummy.wasm")
	Register(dummy, ".custom")

	if !IsSupported(".custom") {
		t.Fatal("expected .custom to be registered")
	}

	Unregister(".CUSTOM")

	if IsSupported(".custom") {
		t.Fatal("expected .custom to be unregistered")
	}
}
