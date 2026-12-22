package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHybridStoreInMemoryOperations(t *testing.T) {
	st := NewHybridStore(100 * 1024 * 1024) // 100 Mo

	if err := st.CheckMemory(1024); err != nil {
		t.Fatalf("expected CheckMemory under threshold to return nil, got: %v", err)
	}

	if err := st.Append([]Item{{"id": 1}, {"id": 2}}); err != nil {
		t.Fatal(err)
	}
	if st.Spilled() || st.TempPath() != "" {
		t.Error("expected HybridStore to stay in memory under threshold")
	}
	if st.Len() != 2 {
		t.Errorf("expected Len() == 2, got %d", st.Len())
	}

	visited := 0
	if err := st.Each(func(_ Item) error {
		visited++
		return nil
	}); err != nil || visited != 2 {
		t.Errorf("expected Each to visit 2 items in RAM, got %d (err=%v)", visited, err)
	}

	if err := st.Replace([]Item{{"id": 42}}); err != nil {
		t.Fatal(err)
	}
	items, err := st.All()
	if err != nil || len(items) != 1 || items[0]["id"] != 42 {
		t.Errorf("unexpected items after RAM Replace: %+v (err=%v)", items, err)
	}

	if err := st.Close(); err != nil {
		t.Fatalf("Close in RAM mode failed: %v", err)
	}
	// Close sur un store dont mem == nil ne doit pas paniquer
	st.mem = nil
	if err := st.Close(); err != nil {
		t.Fatalf("Close with nil mem failed: %v", err)
	}
}

func TestHybridStoreSpillAndPostSpill(t *testing.T) {
	tmpDir := t.TempDir()
	sampleFile := filepath.Join(tmpDir, "big.json")
	if err := os.WriteFile(sampleFile, make([]byte, 2000), 0o644); err != nil {
		t.Fatal(err)
	}

	st := NewHybridStore(100)
	st.SetTempDir(tmpDir)

	spilledCount := 0
	st.OnSpill(func(_ string) {
		spilledCount++
	})

	// Ajoute un item en RAM avant bascule
	if err := st.Append([]Item{{"source": "ram_item"}}); err != nil {
		t.Fatal(err)
	}

	// Déclenche le spill
	if err := st.CheckFileMemory(sampleFile); err != nil {
		t.Fatalf("CheckFileMemory should spill cleanly: %v", err)
	}
	if !st.Spilled() || spilledCount != 1 {
		t.Fatalf("expected single spill, got spilled=%v count=%d", st.Spilled(), spilledCount)
	}

	// Appels suivants à CheckFileMemory / CheckMemory / spillToDisk après bascule (no-op)
	if err := st.CheckFileMemory(sampleFile); err != nil {
		t.Fatalf("subsequent CheckFileMemory after spill should succeed: %v", err)
	}
	if err := st.CheckMemory(999999999); err != nil {
		t.Fatalf("subsequent CheckMemory after spill should succeed: %v", err)
	}
	if err := st.spillToDisk(); err != nil {
		t.Fatalf("idempotent spillToDisk should succeed: %v", err)
	}

	// Configure SetKeepFile après bascule sur disque
	st.SetKeepFile(true)
	tempPath := st.TempPath()

	if err := st.Append([]Item{{"source": "disk_item"}}); err != nil {
		t.Fatal(err)
	}
	if st.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", st.Len())
	}

	items, err := st.All()
	if err != nil || len(items) != 2 {
		t.Fatalf("All() failed after spill: len=%d err=%v", len(items), err)
	}

	count := 0
	_ = st.Each(func(_ Item) error {
		count++
		return nil
	})
	if count != 2 {
		t.Errorf("expected Each to visit 2 items, got %d", count)
	}

	if err := st.Replace([]Item{{"source": "replaced"}}); err != nil {
		t.Fatal(err)
	}
	if st.Len() != 1 {
		t.Errorf("expected Len() == 1 after Replace, got %d", st.Len())
	}

	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if _, err := os.Stat(tempPath); err != nil {
		t.Errorf("expected temp file %s to be preserved with SetKeepFile(true): %v", tempPath, err)
	}
}

func TestHybridStoreSpillErrors(t *testing.T) {
	// 1. Fichier inexistant dans CheckFileMemory
	stMissing := NewHybridStore(100)
	if err := stMissing.CheckFileMemory("nonexistent_file.json"); err == nil {
		t.Error("expected os.Stat error for missing file")
	}

	// 2. Répertoire temporaire inexistant lors de la bascule sur disque
	stBadDir := NewHybridStore(100)
	stBadDir.SetTempDir(filepath.Join(t.TempDir(), "nonexistent_dir"))
	if err := stBadDir.CheckMemory(5000); err == nil {
		t.Error("expected spill to disk error when tempDir does not exist")
	}

	// 3. Échec de flush des items RAM lors de la bascule sur disque
	stBadData := NewHybridStore(100)
	stBadData.SetTempDir(t.TempDir())
	_ = stBadData.Append([]Item{{"unserializable": func() {}}})

	if err := stBadData.CheckMemory(5000); err == nil {
		t.Error("expected flush error when RAM contains unserializable item")
	}
}
