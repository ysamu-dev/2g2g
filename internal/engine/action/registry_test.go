package action

import (
	"context"
	"slices"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestActionRegistry(t *testing.T) {
	// Vérifie les actions natives enregistrées par défaut et leur tri alphabétique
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
