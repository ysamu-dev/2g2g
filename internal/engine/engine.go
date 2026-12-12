package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"2g2g/internal/config"
	"2g2g/internal/format"
	"2g2g/internal/store"

	"github.com/bmatcuk/doublestar/v4"
)

type Options struct {
	DryRun    bool
	MaxMemory uint64
	Verbose   bool
}

func Run(cfg *config.Config, opts Options) error {
	st := store.NewMemoryStore(opts.MaxMemory)
	defer st.Close()

	// 1. Go2Get : Résolution des globs et extraction
	files, err := resolveFiles(cfg.From)
	if err != nil {
		return err
	}

	for _, file := range files {
		if opts.Verbose {
			fmt.Printf("[Go2Get] Lecture de %s...\n", file)
		}

		if err := st.CheckFileMemory(file); err != nil {
			return err
		}

		raw, err := os.ReadFile(file)
		if err != nil {
			if cfg.OnError == "tolerant" {
				fmt.Fprintf(os.Stderr, "[WARN] fichier ignoré (%s): %v\n", file, err)
				continue
			}
			return err
		}

		items, err := format.Parse(format.Ext(file), raw)
		if err != nil {
			if cfg.OnError == "tolerant" {
				fmt.Fprintf(os.Stderr, "[WARN] erreur parsing (%s): %v\n", file, err)
				continue
			}
			return fmt.Errorf("parsing %s: %w", file, err)
		}

		if err := st.Append(items); err != nil {
			return err
		}
	}

	// 2. Transform : Exécution séquentielle du pipeline sur to
	items, err := st.All()
	if err != nil {
		return err
	}

	for _, step := range cfg.To.Pipeline {
		if opts.Verbose {
			fmt.Printf("[Pipeline] Exécution de l'action '%s'...\n", step.Action)
		}
		items, err = executeStep(step, items)
		if err != nil {
			return fmt.Errorf("étape '%s': %w", step.Action, err)
		}
	}
	_ = st.Replace(items)

	// 3. Get2Go : Sérialisation et écriture (ou aperçu --dry-run)
	outBytes, err := format.Serialize(format.Ext(cfg.To.File), items)
	if err != nil {
		return err
	}

	if opts.DryRun {
		fmt.Printf("=== DRY-RUN (%d fichiers sources -> %d items) ===\n", len(files), len(items))
		fmt.Println(string(outBytes))
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(cfg.To.File), 0o755); err != nil {
		return err
	}

	if opts.Verbose {
		fmt.Printf("[Get2Go] Écriture de %s...\n", cfg.To.File)
	}
	return os.WriteFile(cfg.To.File, outBytes, 0o644)
}

func resolveFiles(patterns []string) ([]string, error) {
	var matched []string
	for _, p := range patterns {
		matches, err := doublestar.FilepathGlob(p)
		if err != nil {
			return nil, fmt.Errorf("pattern glob invalide '%s': %w", p, err)
		}
		matched = append(matched, matches...)
	}
	return matched, nil
}

func executeStep(step config.StepConfig, items []store.Item) ([]store.Item, error) {
	// Point d'accroche Wasm (Extism) pour la prochaine étape
	if strings.HasSuffix(step.Action, ".wasm") {
		return nil, fmt.Errorf("exécution plugin Wasm (%s) pas encore branchée", step.Action)
	}

	switch step.Action {
	case "sort":
		field, _ := step.Params["field"].(string)
		order, _ := step.Params["order"].(string)
		if field == "" {
			return nil, fmt.Errorf("le paramètre 'field' est requis pour sort")
		}
		sort.SliceStable(items, func(i, j int) bool {
			a := fmt.Sprintf("%v", items[i][field])
			b := fmt.Sprintf("%v", items[j][field])
			if strings.ToLower(order) == "desc" {
				return a > b
			}
			return a < b
		})
		return items, nil
	default:
		return nil, fmt.Errorf("action inconnue: %s", step.Action)
	}
}
