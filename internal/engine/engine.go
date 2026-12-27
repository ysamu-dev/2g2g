package engine

import (
	"context"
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

func Run(cfg *config.Config, opts Options) error {
	ctx := context.Background()

	st := newStore(opts.MaxMemory)
	if hs, ok := st.(*store.HybridStore); ok && opts.Verbose {
		hs.OnSpill(func(path string) {
			fmt.Fprintf(os.Stderr, "[Store] Memory threshold reached, spilling to %s...\n", path)
		})
	}
	defer func() { _ = st.Close() }()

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

	// 2. Transform : Exécution séquentielle du pipeline via le registre d'actions
	items, err := st.All()
	if err != nil {
		return err
	}

	for _, step := range cfg.To.Pipeline {
		if opts.Verbose {
			fmt.Fprintf(os.Stderr, "[Pipeline] Action '%s' executed...\n", step.Action)
		}
		items, err = action.Execute(ctx, step.Action, items, step.Params)
		if err != nil {
			return fmt.Errorf("step '%s': %w", step.Action, err)
		}
	}

	// Application éventuelle de la limite de sortie après tri/filtrage
	if opts.Limit > 0 && len(items) > opts.Limit {
		items = items[:opts.Limit]
	}
	if err := st.Replace(items); err != nil {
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
