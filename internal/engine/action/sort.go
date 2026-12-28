package action

import (
	"bufio"
	"container/heap"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
	"github.com/vmihailenco/msgpack/v5"
)

const (
	sortFlushBatchSize     = 512
	estimatedSortItemBytes = 512
)

type sortTempFile interface {
	io.ReadWriteSeeker
	Name() string
	Close() error
}

var (
	createSortRunFile = func(dir, pattern string) (sortTempFile, error) {
		return os.CreateTemp(dir, pattern)
	}
	removeSortRunFile = os.Remove
)

func init() {
	RegisterStream("sort", sortStream, sortItems)
}

type sortCriterion struct {
	field string
	desc  bool
}

type indexedItem struct {
	item store.Item
	keys []any
}

// sortRecord est sérialisé dans les fichiers runs MessagePack afin d'éviter
// de réévaluer les expressions expr lors de la fusion K-Way.
type sortRecord struct {
	Keys []any      `msgpack:"k"`
	Item store.Item `msgpack:"i"`
}

type sortPlan struct {
	extractKeys func(index int, item store.Item) ([]any, error)
	less        func(a, b []any) bool
}

func appendSortBatch(dst store.Store, batch []store.Item) error {
	if err := dst.CheckMemory(uint64(len(batch)) * estimatedSortItemBytes); err != nil {
		return err
	}
	return dst.Append(batch)
}

// compileSortPlan valide les paramètres de tri une seule fois et construit les extracteurs et comparateurs.
func compileSortPlan(params map[string]any) (*sortPlan, error) {
	field, _ := params["field"].(string)
	expression, _ := params["expression"].(string)
	rawBy, hasBy := params["by"]
	order, _ := params["order"].(string)

	modes := 0
	if field != "" {
		modes++
	}
	if expression != "" {
		modes++
	}
	if hasBy {
		modes++
	}

	if modes == 0 {
		return nil, fmt.Errorf("one of 'field', 'expression', or 'by' parameter is required for sort")
	}
	if modes > 1 {
		return nil, fmt.Errorf("'field', 'expression', and 'by' parameters are mutually exclusive for sort")
	}

	if order != "" && strings.ToLower(order) != "asc" && strings.ToLower(order) != "desc" {
		return nil, fmt.Errorf("invalid 'order' parameter %q for sort: must be 'asc' or 'desc'", order)
	}
	defaultDesc := strings.ToLower(order) == "desc"

	if hasBy {
		criteria, err := parseSortBy(rawBy)
		if err != nil {
			return nil, err
		}
		return &sortPlan{
			extractKeys: func(_ int, item store.Item) ([]any, error) {
				keys := make([]any, len(criteria))
				for k, c := range criteria {
					keys[k] = item[c.field]
				}
				return keys, nil
			},
			less: func(a, b []any) bool {
				for k, c := range criteria {
					cmp := compareSortKeys(a[k], b[k])
					if cmp == 0 {
						continue
					}
					if c.desc {
						return cmp > 0
					}
					return cmp < 0
				}
				return false
			},
		}, nil
	}

	if expression != "" {
		program, err := expr.Compile(expression, expr.AllowUndefinedVariables())
		if err != nil {
			return nil, fmt.Errorf("invalid sort expression %q: %w", expression, err)
		}
		return &sortPlan{
			extractKeys: func(index int, item store.Item) ([]any, error) {
				val, err := expr.Run(program, map[string]any(item))
				if err != nil {
					return nil, fmt.Errorf("sort evaluation error at item %d: %w", index, err)
				}
				return []any{val}, nil
			},
			less: func(a, b []any) bool {
				cmp := compareSortKeys(a[0], b[0])
				if defaultDesc {
					return cmp > 0
				}
				return cmp < 0
			},
		}, nil
	}

	return &sortPlan{
		extractKeys: func(_ int, item store.Item) ([]any, error) {
			return []any{item[field]}, nil
		},
		less: func(a, b []any) bool {
			cmp := compareSortKeys(a[0], b[0])
			if defaultDesc {
				return cmp > 0
			}
			return cmp < 0
		},
	}, nil
}

// sortItems exécute le tri en mémoire (utilisé par Execute() et les tests unitaires).
func sortItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	plan, err := compileSortPlan(params)
	if err != nil {
		return nil, err
	}

	indexed := make([]indexedItem, len(items))
	for i, item := range items {
		keys, err := plan.extractKeys(i, item)
		if err != nil {
			return nil, err
		}
		indexed[i] = indexedItem{item: item, keys: keys}
	}

	sort.SliceStable(indexed, func(i, j int) bool {
		return plan.less(indexed[i].keys, indexed[j].keys)
	})

	for i, entry := range indexed {
		items[i] = entry.item
	}
	return items, nil
}

// sortStream exécute un tri en mémoire si le budget le permet, sinon bascule automatiquement
// vers un tri externe par fusion K-Way sur disque (External Merge Sort via MessagePack + Min-Heap).
func sortStream(ctx context.Context, src store.Store, dst store.Store, params map[string]any, opts StreamOptions) error {
	plan, err := compileSortPlan(params)
	if err != nil {
		return err
	}

	if src.Len() == 0 {
		return nil
	}

	chunkBudget := uint64(float64(opts.MaxMemory) * 0.50)

	var runs []*sortRunReader
	defer func() {
		for _, r := range runs {
			_ = r.Close()
		}
	}()

	chunk := make([]indexedItem, 0, min(src.Len(), 4096))
	var chunkBytes uint64
	globalIdx := 0

	flushChunkToDisk := func() error {
		if len(chunk) == 0 {
			return nil
		}
		sort.SliceStable(chunk, func(i, j int) bool {
			return plan.less(chunk[i].keys, chunk[j].keys)
		})

		reader, err := writeSortedRun(chunk)
		if err != nil {
			return err
		}
		runs = append(runs, reader)

		clear(chunk)
		chunk = chunk[:0]
		chunkBytes = 0
		runtime.GC()
		return nil
	}

	// Phase 1 : Partitionnement en runs triés
	err = src.Each(func(item store.Item) error {
		if err := ctx.Err(); err != nil {
			return err
		}

		keys, err := plan.extractKeys(globalIdx, item)
		if err != nil {
			return err
		}
		globalIdx++

		chunk = append(chunk, indexedItem{item: item, keys: keys})
		chunkBytes += estimatedSortItemBytes

		if chunkBudget > 0 && chunkBytes >= chunkBudget {
			return flushChunkToDisk()
		}
		return nil
	})
	if err != nil {
		return err
	}

	// Voie rapide 100 % RAM : aucun run disque n'a été nécessaire
	if len(runs) == 0 {
		sort.SliceStable(chunk, func(i, j int) bool {
			return plan.less(chunk[i].keys, chunk[j].keys)
		})

		limit := len(chunk)
		if opts.Limit > 0 && opts.Limit < limit {
			limit = opts.Limit
		}

		batch := make([]store.Item, 0, min(limit, sortFlushBatchSize))
		for i := 0; i < limit; i++ {
			batch = append(batch, chunk[i].item)
			if len(batch) >= sortFlushBatchSize {
				if err := appendSortBatch(dst, batch); err != nil {
					return err
				}
				batch = batch[:0]
			}
		}
		if len(batch) > 0 {
			return appendSortBatch(dst, batch)
		}
		return nil
	}

	// Vide le reliquat éventuel dans un dernier run disque
	if err := flushChunkToDisk(); err != nil {
		return err
	}

	// Phase 2 : Fusion K-Way via un tas min (container/heap)
	return mergeSortedRuns(ctx, runs, dst, plan.less, opts.Limit)
}

type sortRunReader struct {
	file    sortTempFile
	decoder *msgpack.Decoder
	current sortRecord
	hasMore bool
}

func writeSortedRun(entries []indexedItem) (*sortRunReader, error) {
	f, err := createSortRunFile("", "2g2g-sort-run-*.msgpack")
	if err != nil {
		return nil, fmt.Errorf("create sort run file: %w", err)
	}

	bw := bufio.NewWriterSize(f, 64*1024)
	enc := msgpack.NewEncoder(bw)
	enc.SetCustomStructTag("msgpack")

	for _, entry := range entries {
		rec := sortRecord{
			Keys: entry.keys,
			Item: entry.item,
		}
		if err := enc.Encode(&rec); err != nil {
			_ = f.Close()
			_ = removeSortRunFile(f.Name())
			return nil, fmt.Errorf("encode sort run record: %w", err)
		}
	}

	if err := bw.Flush(); err != nil {
		_ = f.Close()
		_ = removeSortRunFile(f.Name())
		return nil, fmt.Errorf("flush sort run file: %w", err)
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		_ = f.Close()
		_ = removeSortRunFile(f.Name())
		return nil, fmt.Errorf("seek sort run file: %w", err)
	}

	br := bufio.NewReaderSize(f, 64*1024)
	dec := msgpack.NewDecoder(br)
	dec.SetCustomStructTag("msgpack")
	dec.SetMapDecoder(func(d *msgpack.Decoder) (any, error) {
		return d.DecodeMap()
	})

	reader := &sortRunReader{
		file:    f,
		decoder: dec,
	}
	if err := reader.advance(); err != nil {
		_ = reader.Close()
		return nil, err
	}
	return reader, nil
}

func (r *sortRunReader) advance() error {
	var rec sortRecord
	err := r.decoder.Decode(&rec)
	if errors.Is(err, io.EOF) {
		r.hasMore = false
		return nil
	}
	if err != nil {
		return fmt.Errorf("decode sort run record: %w", err)
	}
	r.current = rec
	r.hasMore = true
	return nil
}

func (r *sortRunReader) Close() error {
	if r.file == nil {
		return nil
	}
	name := r.file.Name()
	err := r.file.Close()
	_ = removeSortRunFile(name)
	r.file = nil
	return err
}

// mergeHeap implémente heap.Interface pour la fusion K-Way stable (départage par index de run).
type mergeHeap struct {
	runs []*sortRunReader
	less func(a, b []any) bool
}

func (h *mergeHeap) Len() int { return len(h.runs) }

func (h *mergeHeap) Less(i, j int) bool {
	if h.less(h.runs[i].current.Keys, h.runs[j].current.Keys) {
		return true
	}
	if h.less(h.runs[j].current.Keys, h.runs[i].current.Keys) {
		return false
	}
	return i < j
}

func (h *mergeHeap) Swap(i, j int) {
	h.runs[i], h.runs[j] = h.runs[j], h.runs[i]
}

func (h *mergeHeap) Push(x any) {
	h.runs = append(h.runs, x.(*sortRunReader))
}

func (h *mergeHeap) Pop() any {
	n := len(h.runs)
	item := h.runs[n-1]
	h.runs[n-1] = nil
	h.runs = h.runs[:n-1]
	return item
}

func mergeSortedRuns(ctx context.Context, runs []*sortRunReader, dst store.Store, less func(a, b []any) bool, limit int) error {
	h := &mergeHeap{
		runs: make([]*sortRunReader, 0, len(runs)),
		less: less,
	}
	for _, r := range runs {
		if r.hasMore {
			heap.Push(h, r)
		}
	}

	batch := make([]store.Item, 0, sortFlushBatchSize)
	emitted := 0

	for h.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		if limit > 0 && emitted >= limit {
			break
		}

		smallestRun := h.runs[0]
		batch = append(batch, smallestRun.current.Item)
		emitted++

		if len(batch) >= sortFlushBatchSize {
			if err := appendSortBatch(dst, batch); err != nil {
				return err
			}
			batch = batch[:0]
		}

		if err := smallestRun.advance(); err != nil {
			return err
		}
		if smallestRun.hasMore {
			heap.Fix(h, 0)
		} else {
			heap.Pop(h)
		}
	}

	if len(batch) > 0 {
		return appendSortBatch(dst, batch)
	}
	return nil
}

// parseSortBy décode une liste de spécifications "champ" ou "champ:asc|desc".
func parseSortBy(raw any) ([]sortCriterion, error) {
	var specs []string
	switch v := raw.(type) {
	case []string:
		specs = v
	case []any:
		for _, elem := range v {
			s, ok := elem.(string)
			if !ok {
				return nil, fmt.Errorf("invalid 'by' element in sort: expected string")
			}
			specs = append(specs, s)
		}
	default:
		return nil, fmt.Errorf("invalid 'by' parameter in sort: expected a list of strings")
	}

	if len(specs) == 0 {
		return nil, fmt.Errorf("'by' parameter in sort cannot be empty")
	}

	criteria := make([]sortCriterion, 0, len(specs))
	for _, spec := range specs {
		parts := strings.Split(spec, ":")
		if len(parts) > 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, fmt.Errorf("invalid sort criterion %q: expected 'field' or 'field:asc|desc'", spec)
		}

		fieldName := strings.TrimSpace(parts[0])
		desc := false
		if len(parts) == 2 {
			dir := strings.ToLower(strings.TrimSpace(parts[1]))
			switch dir {
			case "asc":
				desc = false
			case "desc":
				desc = true
			default:
				return nil, fmt.Errorf("invalid sort direction %q in %q: must be 'asc' or 'desc'", parts[1], spec)
			}
		}
		criteria = append(criteria, sortCriterion{field: fieldName, desc: desc})
	}

	return criteria, nil
}

// compareSortKeys compare deux clés de tri numériquement si possible, sinon lexicographiquement.
func compareSortKeys(a, b any) int {
	numA, okA := toFloat64(a)
	numB, okB := toFloat64(b)
	if okA && okB {
		if numA < numB {
			return -1
		}
		if numA > numB {
			return 1
		}
		return 0
	}

	strA := fmt.Sprintf("%v", a)
	strB := fmt.Sprintf("%v", b)
	return strings.Compare(strA, strB)
}

// toFloat64 convertit les types numériques Go courants en float64.
func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	default:
		return 0, false
	}
}
