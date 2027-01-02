package engine

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"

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
	minRuntimeMemoryLimitBytes  = 24 * 1024 * 1024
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

func compileLeadingRowBlock(steps []config.StepConfig, verbose bool) ([]action.RowFunc, int, error) {
	var fusedRows []action.RowFunc
	i := 0
	for i < len(steps) {
		rowFn, isRow, err := action.CompileRow(steps[i].Action, steps[i].Params)
		if err != nil {
			return nil, i, fmt.Errorf("step '%s': %w", steps[i].Action, err)
		}
		if !isRow {
			break
		}
		if verbose {
			fmt.Fprintf(os.Stderr, "[Pipeline] Action '%s' fused with ingestion stream...\n", steps[i].Action)
		}
		fusedRows = append(fusedRows, rowFn)
		i++
	}
	return fusedRows, i, nil
}

func applyRowFuncs(ctx context.Context, item store.Item, fns []action.RowFunc) ([]store.Item, error) {
	current := []store.Item{item}
	for _, fn := range fns {
		var next []store.Item
		for _, sub := range current {
			res, err := fn(ctx, sub)
			if err != nil {
				return nil, err
			}
			next = append(next, res...)
		}
		current = next
		if len(current) == 0 {
			break
		}
	}
	return current, nil
}

// readInputItemsStream lit un fichier source item par item (en streaming si le codec le supporte).
func readInputItemsStream(file string, delimiter string, emit func(store.Item) error) error {
	ext := format.Ext(file)
	if format.CanParseStream(ext, delimiter) {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()

		if err := format.ParseStream(ext, f, emit); err != nil {
			if errors.Is(err, errLimitReached) {
				return err
			}
			return fmt.Errorf("parsing %s: %w", file, err)
		}
		return nil
	}

	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	items, err := format.ParseWithDelimiter(ext, raw, delimiter)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", file, err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func Run(cfg *config.Config, opts Options) error {
	if opts.MaxMemory > 0 {
		limit := int64(min(opts.MaxMemory, math.MaxInt64))
		limit = max(limit, minRuntimeMemoryLimitBytes)
		prev := debug.SetMemoryLimit(limit)
		defer debug.SetMemoryLimit(prev)
	}

	ctx := context.Background()

	var customExts []string
	for _, entry := range cfg.Formats {
		for ext, wasmPath := range entry {
			if opts.Verbose {
				fmt.Fprintf(os.Stderr, "[Format] Registering %s -> %s\n", ext, wasmPath)
			}
			format.Register(format.NewWasmCodec(wasmPath), ext)
			customExts = append(customExts, ext)
		}
	}
	if len(customExts) > 0 {
		defer format.Unregister(customExts...)
	}

	files, err := resolveFiles(cfg.From.Files)
	if err != nil {
		return err
	}

	leadingRows, nextStepIdx, err := compileLeadingRowBlock(cfg.To.Pipeline, opts.Verbose)
	if err != nil {
		return err
	}

	activeTemplate := cfg.To.Template
	if opts.ToTemplate != "" {
		activeTemplate = opts.ToTemplate
	}
	outExt := format.Ext(cfg.To.File)
	canStreamOut := !opts.DryRun && activeTemplate == "" && format.CanSerializeStream(outExt, cfg.To.Delimiter)

	// Fast-Path streaming O(1) bout-en-bout : aucune étape globale + sortie streamable (.json, .jsonl, .ndjson)
	isPureStreaming := nextStepIdx == len(cfg.To.Pipeline)
	if isPureStreaming && canStreamOut {
		return runDirectOutputStream(ctx, cfg, opts, files, leadingRows, outExt)
	}

	st := createEngineStore(opts.MaxMemory, opts.Verbose)
	defer func() {
		if st != nil {
			_ = st.Close()
		}
	}()

	// 1. Go2Get + Premier bloc RowFunc fusionné
	if err := ingestFilesIntoStore(ctx, cfg, opts, files, leadingRows, isPureStreaming, st); err != nil {
		return err
	}

	// 2. Transform : Exécution des étapes restantes (sort, dedup, summarize, etc.)
	if nextStepIdx < len(cfg.To.Pipeline) {
		st, err = runPipeline(ctx, st, cfg.To.Pipeline[nextStepIdx:], opts)
		if err != nil {
			return err
		}
	}

	// 3. Get2Go : Écriture streamée directe (évite st.All() et outBytes géant en RAM)
	if canStreamOut {
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Get2Go] Streaming %s serialization and writing...\n", outExt)
		}
		return writeStoreStream(cfg.To.File, outExt, st, opts.Limit)
	}

	// Extraction finale des éléments (formats non streamables ou templates)
	items, err := collectFinalItems(st, opts.Limit)
	if err != nil {
		return err
	}

	var outBytes []byte
	if activeTemplate != "" {
		if opts.Verbose {
			fmt.Fprintln(os.Stderr, "[Get2Go] Rendering output template...")
		}
		outBytes, err = template.Render(activeTemplate, cfg.To.File, items)
	} else {
		outBytes, err = format.SerializeWithDelimiter(outExt, items, cfg.To.Delimiter)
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

func runDirectOutputStream(
	ctx context.Context,
	cfg *config.Config,
	opts Options,
	files []string,
	leadingRows []action.RowFunc,
	outExt string,
) error {
	if err := os.MkdirAll(filepath.Dir(cfg.To.File), 0o750); err != nil {
		return err
	}

	f, err := os.OpenFile(cfg.To.File, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	bw := bufio.NewWriterSize(f, 256*1024)
	memGuard := store.NewMemoryStore(opts.MaxMemory)
	written := 0

	err = format.SerializeStream(outExt, bw, func(yield func(store.Item) error) error {
		for _, file := range files {
			if opts.Limit > 0 && written >= opts.Limit {
				break
			}
			if opts.Verbose {
				fmt.Fprintf(os.Stderr, "[Go2Get -> Get2Go] Streaming %s...\n", file)
			}

			// Vérifie la mémoire uniquement pour les codecs non streamables
			if !format.CanParseStream(format.Ext(file), cfg.From.Delimiter) {
				if err := memGuard.CheckFileMemory(file); err != nil {
					return err
				}
			}

			fileErr := readInputItemsStream(file, cfg.From.Delimiter, func(item store.Item) error {
				outItems, err := applyRowFuncs(ctx, item, leadingRows)
				if err != nil {
					return err
				}
				for _, outItem := range outItems {
					if opts.Limit > 0 && written >= opts.Limit {
						return errLimitReached
					}
					if err := yield(outItem); err != nil {
						return err
					}
					written++
				}
				return nil
			})

			if errors.Is(fileErr, errLimitReached) {
				break
			}
			if fileErr != nil {
				if cfg.OnError == "tolerant" {
					fmt.Fprintf(os.Stderr, "[WARN] file ignored (%s): %v\n", file, fileErr)
					continue
				}
				return fileErr
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return bw.Flush()
}

func ingestFilesIntoStore(
	ctx context.Context,
	cfg *config.Config,
	opts Options,
	files []string,
	leadingRows []action.RowFunc,
	isFinalStage bool,
	st engineStore,
) error {
	batch := make([]store.Item, 0, streamBatchSize)
	emitted := 0

	for _, file := range files {
		if isFinalStage && opts.Limit > 0 && emitted >= opts.Limit {
			break
		}
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Go2Get] Read %s...\n", file)
		}

		// Si le fichier est parsé en streaming, HybridStore gère la mémoire par lots de 512 items.
		// Sinon, on applique la garde préventive CheckFileMemory avant os.ReadFile.
		if !format.CanParseStream(format.Ext(file), cfg.From.Delimiter) {
			if err := st.CheckFileMemory(file); err != nil {
				return err
			}
		}

		fileErr := readInputItemsStream(file, cfg.From.Delimiter, func(item store.Item) error {
			outItems, err := applyRowFuncs(ctx, item, leadingRows)
			if err != nil {
				return err
			}
			for _, outItem := range outItems {
				if isFinalStage && opts.Limit > 0 && emitted >= opts.Limit {
					return errLimitReached
				}
				batch = append(batch, outItem)
				emitted++
				if len(batch) >= streamBatchSize {
					if err := appendStreamBatch(st, batch); err != nil {
						return err
					}
					batch = batch[:0]
				}
			}
			return nil
		})

		if errors.Is(fileErr, errLimitReached) {
			break
		}
		if fileErr != nil {
			if cfg.OnError == "tolerant" {
				fmt.Fprintf(os.Stderr, "[WARN] file ignored (%s): %v\n", file, fileErr)
				continue
			}
			return fileErr
		}
	}

	if len(batch) > 0 {
		return appendStreamBatch(st, batch)
	}
	return nil
}

func writeStoreStream(outPath string, outExt string, st engineStore, limit int) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o750); err != nil {
		return err
	}

	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	bw := bufio.NewWriterSize(f, 256*1024)
	written := 0

	err = format.SerializeStream(outExt, bw, func(yield func(store.Item) error) error {
		eachErr := st.Each(func(item store.Item) error {
			if limit > 0 && written >= limit {
				return errLimitReached
			}
			if err := yield(item); err != nil {
				return err
			}
			written++
			return nil
		})
		if errors.Is(eachErr, errLimitReached) {
			return nil
		}
		return eachErr
	})
	if err != nil {
		return err
	}
	return bw.Flush()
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
				outItems, err := applyRowFuncs(ctx, item, fusedRows)
				if err != nil {
					return err
				}

				for _, outItem := range outItems {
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
