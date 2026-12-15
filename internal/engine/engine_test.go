package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"2g2g/internal/config"
	"2g2g/internal/format"
	"2g2g/internal/store"
)

const testDefaultMem = 256 * 1024 * 1024

func TestEngineEndToEndNTo1(t *testing.T) {
	tmpDir := t.TempDir()

	src1 := filepath.Join(tmpDir, "users_1.json")
	src2 := filepath.Join(tmpDir, "users_2.yaml")
	outFile := filepath.Join(tmpDir, "out", "merged.json")

	_ = os.WriteFile(src1, []byte(`[{"name": "Charlie"}, {"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(src2, []byte("- name: Bob\n"), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    []string{filepath.Join(tmpDir, "users_*")},
		To: config.ToConfig{
			File:      outFile,
			Aggregate: "append",
			Pipeline: []config.StepConfig{
				{
					Action: "sort",
					Params: map[string]any{"field": "name", "order": "asc"},
				},
			},
		},
	}

	if err := Run(cfg, Options{DryRun: false, MaxMemory: testDefaultMem, Verbose: true}); err != nil {
		t.Fatalf("échec exécution moteur : %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("fichier de sortie non créé : %v", err)
	}

	res, err := format.Parse(".json", rawOut)
	if err != nil {
		t.Fatalf("sortie JSON invalide : %v", err)
	}

	if len(res) != 3 {
		t.Fatalf("3 items attendus, obtenu %d", len(res))
	}
	if res[0]["name"] != "Alice" || res[1]["name"] != "Bob" || res[2]["name"] != "Charlie" {
		t.Errorf("tri incorrect : %+v", res)
	}
}

func TestEngineDryRunDoesNotWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "data.json")
	outFile := filepath.Join(tmpDir, "should_not_exist.json")

	_ = os.WriteFile(src, []byte(`[{"id": 1}]`), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    []string{src},
		To:      config.ToConfig{File: outFile},
	}

	if err := Run(cfg, Options{DryRun: true, MaxMemory: testDefaultMem, Verbose: true}); err != nil {
		t.Fatalf("échec dry-run : %v", err)
	}

	if _, err := os.Stat(outFile); !os.IsNotExist(err) {
		t.Error("aucun fichier de sortie ne doit être créé en mode --dry-run")
	}
}

func TestEngineOnErrorTolerantVsStrict(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "1_valid.json")
	brokenSrc := filepath.Join(tmpDir, "2_broken.json")
	subDir := filepath.Join(tmpDir, "3_subdir")
	outFile := filepath.Join(tmpDir, "out.json")

	_ = os.WriteFile(validSrc, []byte(`[{"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(brokenSrc, []byte(`{invalid json`), 0o644)
	_ = os.Mkdir(subDir, 0o755)

	// 1. Mode strict sur erreur de lecture (répertoire)
	strictReadCfg := &config.Config{
		OnError: "strict",
		From:    []string{subDir},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(strictReadCfg, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("le mode 'strict' aurait dû échouer lors de la lecture d'un répertoire")
	}

	// 2. Mode strict sur erreur de parsing JSON
	strictParseCfg := &config.Config{
		OnError: "strict",
		From:    []string{validSrc, brokenSrc},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(strictParseCfg, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("le mode 'strict' aurait dû échouer sur un fichier JSON invalide")
	}

	// 3. Mode tolerant : ignore le répertoire illisible ET le fichier cassé
	tolerantCfg := &config.Config{
		OnError: "tolerant",
		From:    []string{validSrc, subDir, brokenSrc},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(tolerantCfg, Options{MaxMemory: testDefaultMem}); err != nil {
		t.Fatalf("le mode 'tolerant' n'aurait pas dû échouer : %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("fichier de sortie manquant en mode tolerant : %v", err)
	}
	res, _ := format.Parse(".json", rawOut)
	if len(res) != 1 || res[0]["name"] != "Alice" {
		t.Errorf("attendu uniquement Alice, obtenu : %+v", res)
	}
}

func TestEngineErrors(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.json")
	_ = os.WriteFile(validSrc, []byte(`[{"id": 1}]`), 0o644)

	t.Run("pattern glob invalide", func(t *testing.T) {
		cfg := &config.Config{
			From: []string{"[unclosed-glob"},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out.json")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "pattern glob invalide") {
			t.Errorf("attendu erreur glob invalide, obtenu : %v", err)
		}
	})

	t.Run("dépassement budget mémoire", func(t *testing.T) {
		cfg := &config.Config{
			From: []string{validSrc},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out.json")},
		}
		err := Run(cfg, Options{MaxMemory: 1 * 1024 * 1024})
		if err == nil || !strings.Contains(err.Error(), "seuil mémoire dépassé") {
			t.Errorf("attendu erreur de dépassement mémoire, obtenu : %v", err)
		}
	})

	t.Run("erreur étape pipeline", func(t *testing.T) {
		cfg := &config.Config{
			From: []string{validSrc},
			To: config.ToConfig{
				File: filepath.Join(tmpDir, "out.json"),
				Pipeline: []config.StepConfig{
					{Action: "action_inconnue"},
				},
			},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "étape 'action_inconnue'") {
			t.Errorf("attendu erreur d'étape pipeline, obtenu : %v", err)
		}
	})

	t.Run("format de sortie non supporté", func(t *testing.T) {
		cfg := &config.Config{
			From: []string{validSrc},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out.unknown")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil {
			t.Error("attendu erreur de sérialisation pour extension .unknown")
		}
	})

	t.Run("impossible de créer le dossier de sortie", func(t *testing.T) {
		blockingFile := filepath.Join(tmpDir, "not_a_dir")
		_ = os.WriteFile(blockingFile, []byte("block"), 0o644)

		cfg := &config.Config{
			From: []string{validSrc},
			To:   config.ToConfig{File: filepath.Join(blockingFile, "out.json")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil {
			t.Error("attendu erreur MkdirAll lorsque le parent est un fichier")
		}
	})
}

type failingStore struct {
	engineStore
	appendErr error
	allErr    error
}

func (f *failingStore) Append(items []store.Item) error {
	if f.appendErr != nil {
		return f.appendErr
	}
	return f.engineStore.Append(items)
}

func (f *failingStore) All() ([]store.Item, error) {
	if f.allErr != nil {
		return nil, f.allErr
	}
	return f.engineStore.All()
}

func TestEngineStoreErrors(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.json")
	_ = os.WriteFile(validSrc, []byte(`[{"id": 1}]`), 0o644)

	cfg := &config.Config{
		From: []string{validSrc},
		To:   config.ToConfig{File: filepath.Join(tmpDir, "out.json")},
	}

	origNewStore := newStore
	t.Cleanup(func() { newStore = origNewStore })

	t.Run("erreur st.Append", func(t *testing.T) {
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				appendErr:   fmt.Errorf("erreur simulée Append"),
			}
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "erreur simulée Append") {
			t.Errorf("attendu erreur Append, obtenu : %v", err)
		}
	})

	t.Run("erreur st.All", func(t *testing.T) {
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				allErr:      fmt.Errorf("erreur simulée All"),
			}
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "erreur simulée All") {
			t.Errorf("attendu erreur All, obtenu : %v", err)
		}
	})
}
