package action

import (
	"context"
	"testing"

	"2g2g/internal/store"
)

func TestActionRegistry(t *testing.T) {
	// Vérifie les actions connues par défaut (native `sort` + extension `.wasm`)
	if !IsKnown("sort") {
		t.Error("l'action native 'sort' devrait être enregistrée")
	}
	if !IsKnown("./plugins/custom.wasm") {
		t.Error("les fichiers .wasm devraient être reconnus")
	}
	if IsKnown("action_inexistante") {
		t.Error("une action non enregistrée ne devrait pas être reconnue")
	}

	// Enregistrement d'une action custom temporaire
	Register("test_tag", func(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
		for _, item := range items {
			item["tagged"] = params["value"]
		}
		return items, nil
	})
	t.Cleanup(func() { delete(registry, "test_tag") })

	if !IsKnown("test_tag") {
		t.Error("l'action personnalisée 'test_tag' devrait maintenant être reconnue")
	}

	res, err := Execute(context.Background(), "test_tag", []store.Item{{"id": 1}}, map[string]any{"value": true})
	if err != nil {
		t.Fatalf("erreur inattendue lors de l'exécution : %v", err)
	}
	if len(res) != 1 || res[0]["tagged"] != true {
		t.Errorf("l'action enregistrée n'a pas modifié l'item : %+v", res)
	}

	// Vérification de l'erreur sur une action inconnue
	if _, err := Execute(context.Background(), "unknown_step", nil, nil); err == nil {
		t.Error("une erreur était attendue pour une action inconnue")
	}

	// Vérification de l'aiguillage vers le runner Wasm pour les actions `.wasm`
	if _, err := Execute(context.Background(), "inexistant.wasm", []store.Item{{"id": 1}}, nil); err == nil {
		t.Error("une erreur était attendue lors de l'appel à un plugin .wasm inexistant")
	}
}
