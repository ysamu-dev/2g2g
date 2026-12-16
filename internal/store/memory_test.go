package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryStoreCRUD(t *testing.T) {
	st := NewMemoryStore(10 * 1024 * 1024) // 10 Mo
	defer st.Close()

	if err := st.Append([]Item{{"id": 1}, {"id": 2}}); err != nil {
		t.Fatalf("Append error: %v", err)
	}

	items, err := st.All()
	if err != nil || len(items) != 2 {
		t.Fatalf("2 expected items, got %d (err: %v)", len(items), err)
	}

	if err := st.Replace([]Item{{"id": 99}}); err != nil {
		t.Fatalf("Replace error: %v", err)
	}

	items, _ = st.All()
	if len(items) != 1 || items[0]["id"] != 99 {
		t.Errorf("Replace failed, got: %+v", items)
	}
}

func TestCheckFileMemoryThreshold(t *testing.T) {
	tmpDir := t.TempDir()
	sampleFile := filepath.Join(tmpDir, "data.json")

	// Fichier factice de 1000 octets -> estimation 5x = 5000 octets
	if err := os.WriteFile(sampleFile, make([]byte, 1000), 0o644); err != nil {
		t.Fatal(err)
	}

	// Cas 1 : Budget large (50 Mo) -> doit passer sans erreur
	stLarge := NewMemoryStore(50 * 1024 * 1024)
	if err := stLarge.CheckFileMemory(sampleFile); err != nil {
		t.Errorf("should not exceed the threshold with 50 MB: %v", err)
	}

	// Cas 2 : Budget minuscule (100 octets -> seuil 70 octets) -> doit bloquer
	stTiny := NewMemoryStore(100)
	if err := stTiny.CheckFileMemory(sampleFile); err == nil {
		t.Error("should return an error because HeapAlloc + (1000 * 5) > 70 bytes")
	}

	// Cas 3 : Fichier inexistant -> doit retourner une erreur os.Stat
	if err := stLarge.CheckFileMemory(filepath.Join(tmpDir, "missing.json")); err == nil {
		t.Error("an error was expected for a missing file")
	}
}
