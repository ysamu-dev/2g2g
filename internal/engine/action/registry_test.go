package action

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestActionRegistry(t *testing.T) {
	expectedDefault := []string{
		"coerce",
		"compute",
		"dedup",
		"fill",
		"filter",
		"flatten",
		"hash",
		"lookup",
		"mask",
		"omit",
		"pick",
		"rename",
		"sort",
		"summarize",
		"unwind",
	}
	if got := RegisteredNames(); !slices.Equal(got, expectedDefault) {
		t.Errorf("RegisteredNames() expected %v, got %v", expectedDefault, got)
	}

	for _, name := range expectedDefault {
		if !IsKnown(name) {
			t.Errorf("the native %q action should be registered", name)
		}
	}
	if !IsKnown("./plugins/custom.wasm") {
		t.Error(".wasm files should be recognized")
	}
	if IsKnown("unregistered_action") {
		t.Error("an unregistered action should not be recognized")
	}

	// Enregistrement d'une action custom temporaire
	Register("tag_test", func(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
		for _, item := range items {
			item["tagged"] = params["value"]
		}
		return items, nil
	})
	t.Cleanup(func() { delete(registry, "tag_test") })

	if !IsKnown("tag_test") {
		t.Error("the custom action 'tag_test' should now be recognized")
	}

	res, err := Execute(context.Background(), "tag_test", []store.Item{{"id": 1}}, map[string]any{"value": true})
	if err != nil {
		t.Fatalf("unexpected error during execution: %v", err)
	}
	if len(res) != 1 || res[0]["tagged"] != true {
		t.Errorf("the registered action did not modify the item: %+v", res)
	}

	// Vérification de l'erreur sur une action inconnue
	if _, err := Execute(context.Background(), "unknown_step", nil, nil); err == nil {
		t.Error("an error was expected for an unknown action")
	}

	// Vérification de l'aiguillage vers le runner Wasm pour les actions `.wasm`
	if _, err := Execute(context.Background(), "not_found.wasm", []store.Item{{"id": 1}}, nil); err == nil {
		t.Error("an error was expected when calling a not found .wasm plugin")
	}
}

func TestActionRegistryStreamingHelpers(t *testing.T) {
	ctx := context.Background()

	// 1. CompileRow sur plugin .wasm -> false, nil
	if fn, ok, err := CompileRow("./custom.wasm", nil); ok || fn != nil || err != nil {
		t.Errorf("expected (nil, false, nil) for .wasm in CompileRow, got (%v, %v, %v)", fn, ok, err)
	}

	// 2. CompileRow sur action globale non unitaire -> false, nil
	if fn, ok, err := CompileRow("dedup", nil); ok || fn != nil || err != nil {
		t.Errorf("expected (nil, false, nil) for non-row action in CompileRow, got (%v, %v, %v)", fn, ok, err)
	}

	// 3. CompileRow sur action unitaire enregistrée (filter) -> true, nil
	rowFn, ok, err := CompileRow("filter", map[string]any{"condition": "id == 1"})
	if !ok || rowFn == nil || err != nil {
		t.Fatalf("expected valid RowFunc for filter, got ok=%v err=%v", ok, err)
	}
	out, err := rowFn(ctx, store.Item{"id": 1})
	if err != nil || len(out) != 1 {
		t.Fatalf("expected 1 item from compiled filter RowFunc, got len=%d err=%v", len(out), err)
	}

	// 4. RegisterRow wrapper batch lorsque RowFunc retourne une erreur runtime
	RegisterRow("row_err_test", func(_ map[string]any) (RowFunc, error) {
		return func(_ context.Context, _ store.Item) ([]store.Item, error) {
			return nil, errors.New("simulated row failure")
		}, nil
	})
	t.Cleanup(func() {
		delete(rowRegistry, "row_err_test")
		delete(registry, "row_err_test")
	})

	if _, err := Execute(ctx, "row_err_test", []store.Item{{"id": 1}}, nil); err == nil {
		t.Error("expected Execute wrapper to propagate RowFunc error")
	}

	// 5. GetStream sur plugin .wasm -> false
	if fn, ok := GetStream("./custom.wasm"); ok || fn != nil {
		t.Errorf("expected (nil, false) for .wasm in GetStream, got (%v, %v)", fn, ok)
	}

	// 6. GetStream sur action streaming enregistrée (sort) -> true
	if fn, ok := GetStream("sort"); !ok || fn == nil {
		t.Error("expected sort to be returned by GetStream")
	}
}
