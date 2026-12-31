package action

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/vmihailenco/msgpack/v5"
	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestSortAction(t *testing.T) {
	ctx := context.Background()

	t.Run("sort by field ascending and descending", func(t *testing.T) {
		items := []store.Item{
			{"name": "Charlie"},
			{"name": "Alice"},
			{"name": "Bob"},
		}

		asc, err := Execute(ctx, "sort", items, map[string]any{"field": "name", "order": "asc"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if asc[0]["name"] != "Alice" || asc[1]["name"] != "Bob" || asc[2]["name"] != "Charlie" {
			t.Errorf("unexpected ascending order: %+v", asc)
		}

		desc, err := Execute(ctx, "sort", items, map[string]any{"field": "name", "order": "desc"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if desc[0]["name"] != "Charlie" || desc[1]["name"] != "Bob" || desc[2]["name"] != "Alice" {
			t.Errorf("unexpected descending order: %+v", desc)
		}
	})

	t.Run("multi-column sort with 'by'", func(t *testing.T) {
		items := []store.Item{
			{"name": "Alice", "age": 25, "id": 1},
			{"name": "Bob", "age": 30, "id": 2},
			{"name": "Alice", "age": 40, "id": 3},
			{"name": "Alice", "age": 25, "id": 4}, // Égalité parfaite avec id=1 sur name et age
		}

		res, err := Execute(ctx, "sort", items, map[string]any{
			"by": []any{"name", "age:desc"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["id"] != 3 || res[1]["id"] != 1 || res[2]["id"] != 4 || res[3]["id"] != 2 {
			t.Errorf("unexpected multi-column order: %+v", res)
		}

		res2, err := Execute(ctx, "sort", items, map[string]any{
			"by": []string{"name:asc", "age:asc"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res2[0]["id"] != 1 || res2[1]["id"] != 4 || res2[2]["id"] != 3 {
			t.Errorf("unexpected []string multi-column order: %+v", res2)
		}
	})

	t.Run("numeric comparison on numeric types", func(t *testing.T) {
		items := []store.Item{
			{"id": "hundred", "val": 100},
			{"id": "twenty", "val": int64(20)},
			{"id": "twenty_tie", "val": float32(20.0)},
			{"id": "five", "val": 5.5},
		}

		res, err := Execute(ctx, "sort", items, map[string]any{"field": "val"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["id"] != "five" || res[1]["id"] != "twenty" || res[2]["id"] != "twenty_tie" || res[3]["id"] != "hundred" {
			t.Errorf("expected numeric order (5.5, 20, 20, 100), got: %+v", res)
		}
	})

	t.Run("dynamic sort by expr expression", func(t *testing.T) {
		items := []store.Item{
			{"item": "A", "price": 10.0, "qty": 5.0}, // 50
			{"item": "B", "price": 25.0, "qty": 1.0}, // 25
			{"item": "C", "price": 15.0, "qty": 6.0}, // 90
		}

		resDesc, err := Execute(ctx, "sort", items, map[string]any{
			"expression": "price * qty",
			"order":      "desc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resDesc[0]["item"] != "C" || resDesc[1]["item"] != "A" || resDesc[2]["item"] != "B" {
			t.Errorf("expected dynamic descending order C, A, B, got: %+v", resDesc)
		}

		resAsc, err := Execute(ctx, "sort", items, map[string]any{
			"expression": "price * qty",
			"order":      "asc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resAsc[0]["item"] != "B" || resAsc[1]["item"] != "A" || resAsc[2]["item"] != "C" {
			t.Errorf("expected dynamic ascending order B, A, C, got: %+v", resAsc)
		}
	})

	t.Run("validation and runtime errors", func(t *testing.T) {
		errCases := []struct {
			name   string
			items  []store.Item
			params map[string]any
			substr string
		}{
			{
				name:   "missing field, expression and by",
				items:  nil,
				params: map[string]any{},
				substr: "one of 'field', 'expression', or 'by'",
			},
			{
				name:   "mutually exclusive parameters",
				items:  nil,
				params: map[string]any{"field": "name", "by": []string{"name:asc"}},
				substr: "mutually exclusive",
			},
			{
				name:   "invalid order parameter",
				items:  nil,
				params: map[string]any{"field": "name", "order": "random"},
				substr: "invalid 'order' parameter",
			},
			{
				name:   "invalid by type",
				items:  nil,
				params: map[string]any{"by": "name:asc"},
				substr: "expected a list of strings",
			},
			{
				name:   "invalid by element type",
				items:  nil,
				params: map[string]any{"by": []any{123}},
				substr: "expected string",
			},
			{
				name:   "empty by slice",
				items:  nil,
				params: map[string]any{"by": []string{}},
				substr: "cannot be empty",
			},
			{
				name:   "malformed by criterion",
				items:  nil,
				params: map[string]any{"by": []string{"name:asc:extra"}},
				substr: "invalid sort criterion",
			},
			{
				name:   "invalid by direction",
				items:  nil,
				params: map[string]any{"by": []string{"name:sideways"}},
				substr: "invalid sort direction",
			},
			{
				name:   "invalid expr syntax",
				items:  nil,
				params: map[string]any{"expression": "price *"},
				substr: "invalid sort expression",
			},
			{
				name:   "runtime evaluation error",
				items:  []store.Item{{"x": "not-a-number"}},
				params: map[string]any{"expression": "x / 2"},
				substr: "sort evaluation error",
			},
		}

		for _, tc := range errCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := Execute(ctx, "sort", tc.items, tc.params)
				if err == nil || !strings.Contains(err.Error(), tc.substr) {
					t.Errorf("expected error containing %q, got %v", tc.substr, err)
				}
			})
		}
	})
}

func TestSortStream_InMemoryAndExternalMergeSort(t *testing.T) {
	ctx := context.Background()

	streamFn, ok := GetStream("sort")
	if !ok {
		t.Fatal("expected sort to be registered as StreamFunc")
	}

	t.Run("empty source store", func(t *testing.T) {
		src := store.NewMemoryStore(0)
		dst := store.NewMemoryStore(0)
		defer func() {
			_ = src.Close()
			_ = dst.Close()
		}()

		err := streamFn(ctx, src, dst, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 1024 * 1024})
		if err != nil || dst.Len() != 0 {
			t.Fatalf("expected empty destination without error, got len=%d err=%v", dst.Len(), err)
		}
	})

	t.Run("in-memory fast path with batch flush (> 512 items) and limit", func(t *testing.T) {
		src := store.NewMemoryStore(0)
		dst := store.NewMemoryStore(0)
		defer func() {
			_ = src.Close()
			_ = dst.Close()
		}()

		const total = 1200
		items := make([]store.Item, total)
		for i := 0; i < total; i++ {
			items[i] = store.Item{"id": total - i}
		}
		_ = src.Append(items)

		// Sans limite : doit flusher plusieurs lots de 512 items
		err := streamFn(ctx, src, dst, map[string]any{"field": "id", "order": "asc"}, StreamOptions{
			MaxMemory: 100 * 1024 * 1024,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		res, _ := dst.All()
		if len(res) != total || res[0]["id"] != 1 || res[total-1]["id"] != total {
			t.Fatalf("unexpected sorted result: len=%d first=%v last=%v", len(res), res[0]["id"], res[total-1]["id"])
		}

		// Avec limite (ex: 600 items)
		dstLimited := store.NewMemoryStore(0)
		defer func() { _ = dstLimited.Close() }()

		err = streamFn(ctx, src, dstLimited, map[string]any{"field": "id", "order": "asc"}, StreamOptions{
			MaxMemory: 100 * 1024 * 1024,
			Limit:     600,
		})
		if err != nil {
			t.Fatalf("unexpected error with limit: %v", err)
		}
		if dstLimited.Len() != 600 {
			t.Fatalf("expected 600 items with limit, got %d", dstLimited.Len())
		}
	})

	t.Run("external K-Way merge sort on disk with ties and limit", func(t *testing.T) {
		src := store.NewMemoryStore(0)
		dst := store.NewHybridStore(50 * 1024) // Petit budget pour forcer aussi le spill de dst
		dst.SetTempDir(t.TempDir())
		defer func() {
			_ = src.Close()
			_ = dst.Close()
		}()

		// 1 500 items avec égalités volontaires (group: id % 10) pour tester la stabilité entre runs
		const total = 1500
		items := make([]store.Item, total)
		for i := 0; i < total; i++ {
			items[i] = store.Item{
				"group": (total - i) % 10,
				"seq":   i,
				"label": fmt.Sprintf("item_%04d", i),
			}
		}
		_ = src.Append(items)

		// MaxMemory minuscule (4 Ko -> chunkBudget = 2 Ko = ~4 items/run) pour forcer la création de nombreux runs disque et la fusion heap
		err := streamFn(ctx, src, dst, map[string]any{"field": "group", "order": "asc"}, StreamOptions{
			MaxMemory: 4 * 1024,
		})
		if err != nil {
			t.Fatalf("external merge sort failed: %v", err)
		}

		res, err := dst.All()
		if err != nil {
			t.Fatalf("dst.All failed: %v", err)
		}
		if len(res) != total {
			t.Fatalf("expected %d items after external merge sort, got %d", total, len(res))
		}

		// Vérifie l'ordre croissant sur group ET la stabilité (seq croissant à l'intérieur d'un même group)
		for i := 1; i < len(res); i++ {
			prevGroup := toInt(res[i-1]["group"])
			currGroup := toInt(res[i]["group"])
			if prevGroup > currGroup {
				t.Fatalf("unsorted at index %d: %d > %d", i, prevGroup, currGroup)
			}
			if prevGroup == currGroup {
				prevSeq := toInt(res[i-1]["seq"])
				currSeq := toInt(res[i]["seq"])
				if prevSeq > currSeq {
					t.Fatalf("unstable sort across runs at index %d: seq %d > %d", i, prevSeq, currSeq)
				}
			}
		}

		// Vérifie l'arrêt anticipé avec Limit pendant la fusion K-Way
		dstLimited := store.NewMemoryStore(0)
		defer func() { _ = dstLimited.Close() }()

		err = streamFn(ctx, src, dstLimited, map[string]any{"field": "group", "order": "asc"}, StreamOptions{
			MaxMemory: 4 * 1024,
			Limit:     550, // > sortFlushBatchSize (512) pour tester à la fois le flush intermédiaire et le reliquat
		})
		if err != nil || dstLimited.Len() != 550 {
			t.Fatalf("expected 550 items from limited external merge sort, got len=%d err=%v", dstLimited.Len(), err)
		}
	})

	t.Run("context cancellation and plan/eval errors", func(t *testing.T) {
		src := store.NewMemoryStore(0)
		dst := store.NewMemoryStore(0)
		defer func() {
			_ = src.Close()
			_ = dst.Close()
		}()
		_ = src.Append([]store.Item{{"x": "bad"}, {"x": "bad2"}})
		// Erreur de compilation du plan
		if err := streamFn(ctx, src, dst, map[string]any{}, StreamOptions{}); err == nil {
			t.Error("expected error for missing sort parameters")
		}
		// Erreur d'évaluation expr pendant le streaming
		if err := streamFn(ctx, src, dst, map[string]any{"expression": "x / 2"}, StreamOptions{}); err == nil {
			t.Error("expected runtime eval error in sortStream")
		}
		// Annulation de contexte
		canceledCtx, cancel := context.WithCancel(ctx)
		cancel()
		if err := streamFn(canceledCtx, src, dst, map[string]any{"field": "x"}, StreamOptions{}); err == nil {
			t.Error("expected context canceled error")
		}
	})
}

func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case uint64:
		return int(n)
	default:
		return 0
	}
}

type faultSortFile struct {
	buf      bytes.Buffer
	pos      int64
	writeErr error
	seekErr  error
	readErr  error
}

func (f *faultSortFile) Name() string { return "/tmp/fault-sort.msgpack" }
func (f *faultSortFile) Close() error { return nil }
func (f *faultSortFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	n, err := f.buf.Write(p)
	f.pos += int64(n)
	return n, err
}
func (f *faultSortFile) Read(p []byte) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	data := f.buf.Bytes()
	if f.pos >= int64(len(data)) {
		return 0, io.EOF
	}
	n := copy(p, data[f.pos:])
	f.pos += int64(n)
	return n, nil
}
func (f *faultSortFile) Seek(offset int64, whence int) (int64, error) {
	if f.seekErr != nil {
		return 0, f.seekErr
	}
	if whence == io.SeekStart {
		f.pos = offset
	}
	return f.pos, nil
}

type failingSortStore struct {
	store.Store
	checkErr  error
	appendErr error
}

func (f *failingSortStore) CheckMemory(b uint64) error {
	if f.checkErr != nil {
		return f.checkErr
	}
	return f.Store.CheckMemory(b)
}

func (f *failingSortStore) Append(items []store.Item) error {
	if f.appendErr != nil {
		return f.appendErr
	}
	return f.Store.Append(items)
}

func TestSortStream_DefensiveErrors(t *testing.T) {
	ctx := context.Background()
	streamFn, _ := GetStream("sort")

	origCreate := createSortRunFile
	t.Cleanup(func() { createSortRunFile = origCreate })

	src := store.NewMemoryStore(0)
	_ = src.Append([]store.Item{{"id": 1}, {"id": 2}, {"id": 3}})
	defer func() { _ = src.Close() }()

	// 1. Erreur CheckMemory / Append sur dst (voie rapide RAM + flush final + mergeSortedRuns)
	badDst := &failingSortStore{Store: store.NewMemoryStore(0), checkErr: errors.New("mem check failed")}
	if err := streamFn(ctx, src, badDst, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 10 * 1024 * 1024}); err == nil {
		t.Error("expected CheckMemory error in fast path")
	}

	// Même erreur lors du flush de batch (> 512 items) en voie rapide
	bigSrc := store.NewMemoryStore(0)
	bigItems := make([]store.Item, 600)
	for i := range bigItems {
		bigItems[i] = store.Item{"id": i}
	}
	_ = bigSrc.Append(bigItems)
	defer func() { _ = bigSrc.Close() }()

	if err := streamFn(ctx, bigSrc, badDst, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 10 * 1024 * 1024}); err == nil {
		t.Error("expected CheckMemory error during fast path batch flush")
	}

	// Erreur CheckMemory dans mergeSortedRuns (batch flush et reliquat)
	if err := streamFn(ctx, bigSrc, badDst, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 1024}); err == nil {
		t.Error("expected CheckMemory error in mergeSortedRuns batch")
	}
	if err := streamFn(ctx, src, badDst, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected CheckMemory error in mergeSortedRuns remainder")
	}

	// 2. Erreur CreateTemp dans writeSortedRun
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return nil, errors.New("create temp failed")
	}
	if err := streamFn(ctx, src, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected create sort run error")
	}

	// 3. Erreur Encode (valeur non sérialisable) dans writeSortedRun
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return &faultSortFile{}, nil
	}
	badItemSrc := store.NewMemoryStore(0)
	_ = badItemSrc.Append([]store.Item{{"id": 1, "fn": func() {}}})
	if err := streamFn(ctx, badItemSrc, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected encode sort run error")
	}

	// 4. Erreur Flush dans writeSortedRun
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return &faultSortFile{writeErr: errors.New("flush failed")}, nil
	}
	if err := streamFn(ctx, src, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected flush sort run error")
	}

	// 5. Erreur Seek dans writeSortedRun
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return &faultSortFile{seekErr: errors.New("seek failed")}, nil
	}
	if err := streamFn(ctx, src, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected seek sort run error")
	}

	// 6. Erreur Decode dans advance() (initiale ou lors de la fusion)
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return &faultSortFile{readErr: errors.New("decode failed")}, nil
	}
	if err := streamFn(ctx, src, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 512}); err == nil {
		t.Error("expected decode sort run error")
	}

	// 7. Annulation de contexte pendant mergeSortedRuns
	createSortRunFile = func(dir, pattern string) (sortTempFile, error) {
		return os.CreateTemp(dir, pattern)
	}
	// Annule le contexte dès que dst.Append est appelé dans mergeSortedRuns
	cancelCtx, cancel := context.WithCancel(ctx)
	cancelDst := &failingSortStore{
		Store:    store.NewMemoryStore(0),
		checkErr: nil,
	}
	// Wrapper pour annuler le contexte pendant le merge
	_ = cancelCtx
	cancel()
	// Test direct de mergeSortedRuns avec contexte annulé et runs actifs
	r1, err := writeSortedRun([]indexedItem{{item: store.Item{"id": 1}, keys: []any{1}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r1.Close() }()
	if err := mergeSortedRuns(cancelCtx, []*sortRunReader{r1}, cancelDst, func(a, b []any) bool { return false }, 0); err == nil {
		t.Error("expected context canceled error in mergeSortedRuns")
	}
}

func TestSortStream_EqualKeysCoverage(t *testing.T) {
	const testMem = 512 * 1024 * 1024
	src := store.NewMemoryStore(testMem)
	_ = src.Append([]store.Item{
		{"id": 1, "score": 10.0},
		{"id": 2, "score": 10.0},
		{"id": 3, "score": 5.0},
	})
	dst := store.NewMemoryStore(testMem)

	err := sortStream(context.Background(), src, dst, map[string]any{
		"field": "score",
		"order": "asc",
	}, StreamOptions{MaxMemory: testMem})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, _ := dst.All()
	if len(got) != 3 || got[1]["id"] != 1 || got[2]["id"] != 2 {
		t.Errorf("expected stable sort preserving order of equal keys, got: %+v", got)
	}
}

func TestSortStream_RemainingBranches(t *testing.T) {
	ctx := context.Background()
	streamFn, _ := GetStream("sort")

	origCreate := createSortRunFile
	t.Cleanup(func() { createSortRunFile = origCreate })

	// 1. Multiple exact de 512 items (voie rapide RAM ET fusion disque) -> couvre les `return nil` quand len(batch) == 0
	exact512Src := store.NewMemoryStore(0)
	items512 := make([]store.Item, 512)
	for i := 0; i < 512; i++ {
		items512[i] = store.Item{
			"id":   512 - i,
			"meta": map[string]any{"nested": i}, // Déclenche dec.SetMapDecoder lors du décodage MessagePack
		}
	}
	_ = exact512Src.Append(items512)
	defer func() { _ = exact512Src.Close() }()

	// Voie rapide RAM (512 items exacts)
	dstRAM := store.NewMemoryStore(0)
	if err := streamFn(ctx, exact512Src, dstRAM, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 10 * 1024 * 1024}); err != nil {
		t.Fatalf("unexpected error on exact 512 fast path: %v", err)
	}
	_ = dstRAM.Close()

	// Fusion disque K-Way (512 items exacts avec maps imbriquées)
	dstDisk := store.NewMemoryStore(0)
	if err := streamFn(ctx, exact512Src, dstDisk, map[string]any{"field": "id"}, StreamOptions{MaxMemory: 2048}); err != nil {
		t.Fatalf("unexpected error on exact 512 external sort: %v", err)
	}
	_ = dstDisk.Close()

	// 2. Échec de flushChunkToDisk sur le reliquat final (1er run OK, 2e run échoue)
	createCalls := 0
	createSortRunFile = func(dir, pattern string) (sortTempFile, error) {
		createCalls++
		if createCalls == 2 {
			return nil, errors.New("second run creation failed")
		}
		return os.CreateTemp(dir, pattern)
	}
	src3 := store.NewMemoryStore(0)
	_ = src3.Append([]store.Item{{"id": 1}, {"id": 2}, {"id": 3}})
	defer func() { _ = src3.Close() }()

	if err := streamFn(ctx, src3, store.NewMemoryStore(0), map[string]any{"field": "id"}, StreamOptions{MaxMemory: 2048}); err == nil {
		t.Error("expected error on final flushChunkToDisk")
	}

	// 3. Double Close() sur sortRunReader (r.file == nil) + erreur advance() au 2e item dans mergeSortedRuns
	createSortRunFile = func(_, _ string) (sortTempFile, error) {
		return &faultSortFile{}, nil
	}
	r, err := writeSortedRun([]indexedItem{
		{item: store.Item{"id": 1}, keys: []any{1}},
		{item: store.Item{"id": 2}, keys: []any{2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Le 1er enregistrement a déjà été lu par writeSortedRun ; on injecte une erreur I/O pour la lecture suivante
	r.file.(*faultSortFile).readErr = errors.New("corrupted 2nd record")
	// Force le décodeur à relire depuis r.file en vidant son buffer interne
	r.decoder = msgpack.NewDecoder(r.file)

	if err := mergeSortedRuns(ctx, []*sortRunReader{r}, store.NewMemoryStore(0), func(a, b []any) bool { return false }, 0); err == nil {
		t.Error("expected advance() decode error on 2nd item during merge")
	}
	// Double Close explicite
	_ = r.Close()
	if err := r.Close(); err != nil {
		t.Errorf("second Close on sortRunReader should return nil, got: %v", err)
	}
}
