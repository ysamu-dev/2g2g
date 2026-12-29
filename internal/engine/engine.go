package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ysamu-dev/2g2g/v2/internal/config"
	"github.com/ysamu-dev/2g2g/v2/internal/engine/action"
	"github.com/ysamu-dev/2g2g/v2/internal/format"
	"github.com/ysamu-dev/2g2g/v2/internal/store"
	"github.com/ysamu-dev/2g2g/v2/internal/template"

	"github.com/bmatcuk/doublestar/v4"
)

const (
	streamBatchSize             = 512
	estimatedBytesPerStreamItem = 512
)

var errLimitReached = errors.New("output limit reached")

type Options struct {
	DryRun     bool
	MaxMemory  uint64
	Verbose    bool
	Limit      int
	ToTemplate string
}

type engineStore interface {
	store.Store
	CheckFileMemory(path string) error
}

var newStore = func(maxMemory uint64) engineStore {
	return store.NewHybridStore(maxMemory)
}

func createEngineStore(maxMemory uint64, verbose bool) engineStore {
	st := newStore(maxMemory)
	if hs, ok := st.(*store.HybridStore); ok && verbose {
		hs.OnSpill(func(path string) {
			fmt.Fprintf(os.Stderr, "[Store] Memory threshold reached, spilling to %s...\n", path)
		})
	}
	return st
}

func Run(cfg *config.Config, opts Options) error {
	ctx := context.Background()

	st := createEngineStore(opts.MaxMemory, opts.Verbose)
	defer func() {
		if st != nil {
			_ = st.Close()
		}
	}()

	// 1. Go2Get : Résolution des globs et extraction
	files, err := resolveFiles(cfg.From.Files)
	if err != nil {
		return err
	}

	for _, file := range files {
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Go2Get] Read %s...\n", file)
		}

		if err := st.CheckFileMemory(file); err != nil {
			return err
		}

		raw, err := os.ReadFile(file)
		if err != nil {
			if cfg.OnError == "tolerant" {
				fmt.Fprintf(os.Stderr, "[WARN] file ignored (%s): %v\n", file, err)
				continue
			}
			return err
		}

		items, err := format.ParseWithDelimiter(format.Ext(file), raw, cfg.From.Delimiter)
		if err != nil {
			if cfg.OnError == "tolerant" {
				fmt.Fprintf(os.Stderr, "[WARN] parsing error (%s): %v\n", file, err)
				continue
			}
			return fmt.Errorf("parsing %s: %w", file, err)
		}

		if err := st.Append(items); err != nil {
			return err
		}
	}

	// 2. Transform : Exécution du pipeline (streaming O(1) + tri externe K-Way + actions globales)
	st, err = runPipeline(ctx, st, cfg.To.Pipeline, opts)
	if err != nil {
		return err
	}

	// Extraction finale des éléments (bornée par opts.Limit si défini)
	items, err := collectFinalItems(st, opts.Limit)
	if err != nil {
		return err
	}

	// 3. Get2Go : Rendu template ou sérialisation native, puis écriture (ou stdout en --dry-run)
	activeTemplate := cfg.To.Template
	if opts.ToTemplate != "" {
		activeTemplate = opts.ToTemplate
	}

	var outBytes []byte
	if activeTemplate != "" {
		if opts.Verbose {
			fmt.Fprintln(os.Stderr, "[Get2Go] Rendering output template...")
		}
		outBytes, err = template.Render(activeTemplate, cfg.To.File, items)
	} else {
		outBytes, err = format.SerializeWithDelimiter(format.Ext(cfg.To.File), items, cfg.To.Delimiter)
	}
	if err != nil {
		return err
	}

	if opts.DryRun {
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Dry-Run] %d source files -> %d items\n", len(files), len(items))
		}
		os.Stdout.Write(outBytes)
		if len(outBytes) > 0 && outBytes[len(outBytes)-1] != '\n' {
			os.Stdout.Write([]byte("\n"))
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(cfg.To.File), 0o750); err != nil {
		return err
	}

	if opts.Verbose {
		fmt.Fprintln(os.Stderr, "[Get2Go] Serialization and writing...")
	}
	return os.WriteFile(cfg.To.File, outBytes, 0o600)
}

func appendStreamBatch(st engineStore, batch []store.Item) error {
	if err := st.CheckMemory(uint64(len(batch)) * estimatedBytesPerStreamItem); err != nil {
		return err
	}
	return st.Append(batch)
}

func runPipeline(ctx context.Context, st engineStore, steps []config.StepConfig, opts Options) (engineStore, error) {
	i := 0
	for i < len(steps) {
		// 1. Regroupe toutes les étapes consécutives supportant le streaming unitaire (RowFunc)
		var fusedRows []action.RowFunc
		for i < len(steps) {
			rowFn, isRow, err := action.CompileRow(steps[i].Action, steps[i].Params)
			if err != nil {
				return st, fmt.Errorf("step '%s': %w", steps[i].Action, err)
			}
			if !isRow {
				break
			}
			if opts.Verbose {
				fmt.Fprintf(os.Stderr, "[Pipeline] Action '%s' queued for streaming...\n", steps[i].Action)
			}
			fusedRows = append(fusedRows, rowFn)
			i++
		}

		if len(fusedRows) > 0 {
			isFinalStage := i == len(steps)
			nextStore := createEngineStore(opts.MaxMemory, opts.Verbose)
			batch := make([]store.Item, 0, streamBatchSize)
			emitted := 0

			err := st.Each(func(item store.Item) error {
				current := []store.Item{item}
				for _, fn := range fusedRows {
					var next []store.Item
					for _, sub := range current {
						res, err := fn(ctx, sub)
						if err != nil {
							return err
						}
						next = append(next, res...)
					}
					current = next
					if len(current) == 0 {
						break
					}
				}

				for _, outItem := range current {
					if isFinalStage && opts.Limit > 0 && emitted >= opts.Limit {
						return errLimitReached
					}
					batch = append(batch, outItem)
					emitted++

					if len(batch) >= streamBatchSize {
						if err := appendStreamBatch(nextStore, batch); err != nil {
							return err
						}
						batch = batch[:0]
					}
				}
				return nil
			})

			if err != nil && !errors.Is(err, errLimitReached) {
				_ = nextStore.Close()
				return st, err
			}

			if len(batch) > 0 {
				if err := appendStreamBatch(nextStore, batch); err != nil {
					_ = nextStore.Close()
					return st, err
				}
			}

			_ = st.Close()
			st = nextStore
			continue
		}

		// 2. Exécution d'une action streaming de niveau store (ex: External Merge Sort)
		step := steps[i]
		if streamFn, isStream := action.GetStream(step.Action); isStream {
			if opts.Verbose {
				fmt.Fprintf(os.Stderr, "[Pipeline] Streaming store action '%s'...\n", step.Action)
			}

			nextStore := createEngineStore(opts.MaxMemory, opts.Verbose)
			streamOpts := action.StreamOptions{
				MaxMemory: opts.MaxMemory,
			}
			if i == len(steps)-1 && opts.Limit > 0 {
				streamOpts.Limit = opts.Limit
			}

			if err := streamFn(ctx, st, nextStore, step.Params, streamOpts); err != nil {
				_ = nextStore.Close()
				return st, fmt.Errorf("step '%s': %w", step.Action, err)
			}

			_ = st.Close()
			st = nextStore
			i++
			continue
		}

		// 3. Exécution d'une action globale classique (dedup, summarize, lookup, .wasm)
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Pipeline] Action '%s' executed...\n", step.Action)
		}

		items, err := st.All()
		if err != nil {
			return st, err
		}

		items, err = action.Execute(ctx, step.Action, items, step.Params)
		if err != nil {
			return st, fmt.Errorf("step '%s': %w", step.Action, err)
		}

		if err := st.Replace(items); err != nil {
			return st, err
		}
		i++
	}

	return st, nil
}

func collectFinalItems(st engineStore, limit int) ([]store.Item, error) {
	if limit <= 0 {
		return st.All()
	}

	capacity := min(st.Len(), limit)
	items := make([]store.Item, 0, capacity)
	err := st.Each(func(item store.Item) error {
		if len(items) >= limit {
			return errLimitReached
		}
		items = append(items, item)
		return nil
	})
	if err != nil && !errors.Is(err, errLimitReached) {
		return nil, err
	}
	return items, nil
}

func resolveFiles(patterns []string) ([]string, error) {
	var matched []string
	for _, p := range patterns {
		matches, err := doublestar.FilepathGlob(p)
		if err != nil {
			return nil, fmt.Errorf("invalid glob pattern '%s': %w", p, err)
		}
		matched = append(matched, matches...)
	}
	return matched, nil
}
