package store

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTempFileStoreCRUDAndCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	st, err := NewTempFileStore(tmpDir)
	if err != nil {
		t.Fatalf("NewTempFileStore failed: %v", err)
	}

	tempPath := st.Path()
	if tempPath == "" {
		t.Fatal("expected non-empty temp file path")
	}
	if _, err := os.Stat(tempPath); err != nil {
		t.Fatalf("temp file should exist on disk: %v", err)
	}

	// Lecture sur un store vide (count == 0)
	emptyItems, err := st.All()
	if err != nil || len(emptyItems) != 0 {
		t.Fatalf("expected 0 items on empty store, got %d (err=%v)", len(emptyItems), err)
	}

	// Append par lots multiples, incluant une map à l'intérieur d'un slice []any
	// afin de déclencher dec.SetMapDecoder et garantir map[string]any au lieu de map[any]any
	if err := st.Append([]Item{
		{"name": "Alice", "age": int64(30), "active": true},
		{"name": "Bob", "age": int64(25), "active": false},
	}); err != nil {
		t.Fatalf("first Append failed: %v", err)
	}
	if err := st.Append([]Item{
		{
			"name":  "Charlie",
			"score": 98.5,
			"tags":  []any{map[string]any{"role": "admin"}},
		},
	}); err != nil {
		t.Fatalf("second Append failed: %v", err)
	}

	if st.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", st.Len())
	}
	if err := st.CheckMemory(1024); err != nil {
		t.Fatalf("CheckMemory on TempFileStore should be a no-op: %v", err)
	}

	// Lecture streaming via Each + propagation d'erreur du callback
	var names []string
	if err := st.Each(func(item Item) error {
		names = append(names, item["name"].(string))
		return nil
	}); err != nil {
		t.Fatalf("Each failed: %v", err)
	}
	if len(names) != 3 || names[0] != "Alice" || names[1] != "Bob" || names[2] != "Charlie" {
		t.Errorf("unexpected Each order/values: %v", names)
	}

	sentinel := errors.New("abort each")
	if err := st.Each(func(_ Item) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error from Each, got %v", err)
	}

	// Lecture complète via All + vérification du typage map[string]any dans []any
	all, err := st.All()
	if err != nil || len(all) != 3 {
		t.Fatalf("All failed: len=%d err=%v", len(all), err)
	}
	tags, ok := all[2]["tags"].([]any)
	if !ok || len(tags) != 1 {
		t.Fatalf("expected []any tags, got: %#v", all[2]["tags"])
	}
	tagMap, ok := tags[0].(map[string]any)
	if !ok || tagMap["role"] != "admin" {
		t.Errorf("expected nested map[string]any with role=admin, got: %#v", tags[0])
	}

	// Replace réécrit entièrement le fichier temporaire
	if err := st.Replace([]Item{{"name": "Solo"}}); err != nil {
		t.Fatalf("Replace failed: %v", err)
	}
	if st.Len() != 1 {
		t.Fatalf("expected Len() == 1 after Replace, got %d", st.Len())
	}

	// Close est idempotent et supprime le fichier par défaut
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("second Close should be a no-op: %v", err)
	}
	if _, err := os.Stat(tempPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected temp file %s to be deleted on Close, stat err=%v", tempPath, err)
	}

	// Opérations après Close doivent échouer proprement
	if err := st.Append([]Item{{"x": 1}}); err == nil {
		t.Error("expected error on Append after Close")
	}
	if err := st.Each(func(_ Item) error { return nil }); err == nil {
		t.Error("expected error on Each after Close")
	}
	if err := st.Replace(nil); err == nil {
		t.Error("expected error on Replace after Close")
	}
}

// faultTempFile simule des pannes I/O ciblées (Seek, Truncate, Close) pour couvrir chaque branche défensive.
type faultTempFile struct {
	buf         bytes.Buffer
	pos         int64
	seekErrAt   int
	seekCalls   int
	writeErr    error
	truncateErr error
	closeErr    error
}

func (f *faultTempFile) Name() string { return "/tmp/fault.msgpack" }

func (f *faultTempFile) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	n, err := f.buf.Write(p)
	f.pos += int64(n)
	return n, err
}

func (f *faultTempFile) Read(p []byte) (int, error) {
	data := f.buf.Bytes()
	if f.pos >= int64(len(data)) {
		return 0, io.EOF
	}
	n := copy(p, data[f.pos:])
	f.pos += int64(n)
	return n, nil
}

func (f *faultTempFile) Seek(offset int64, whence int) (int64, error) {
	f.seekCalls++
	if f.seekErrAt > 0 && f.seekCalls == f.seekErrAt {
		return 0, errors.New("simulated seek failure")
	}
	switch whence {
	case io.SeekStart:
		f.pos = offset
	case io.SeekEnd:
		f.pos = int64(f.buf.Len()) + offset
	}
	return f.pos, nil
}

func (f *faultTempFile) Truncate(size int64) error {
	if f.truncateErr != nil {
		return f.truncateErr
	}
	f.buf.Truncate(int(size))
	return nil
}

func (f *faultTempFile) Close() error {
	return f.closeErr
}

func TestTempFileStoreErrorsAndEdgeCases(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Nil receiver Path()
	var nilStore *TempFileStore
	if nilStore.Path() != "" {
		t.Error("expected empty Path() on nil TempFileStore")
	}

	// 2. Erreur d'encodage MessagePack (type non sérialisable)
	st, err := NewTempFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	if err := st.Append([]Item{{"bad": func() {}}}); err == nil {
		t.Error("expected msgpack encode error for unsupported func type")
	}

	// 3. Erreur de décodage sur fichier corrompu
	stCorrupt, err := NewTempFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer stCorrupt.Close()

	_ = stCorrupt.Append([]Item{{"ok": "value"}})
	_ = stCorrupt.writer.Flush()
	_ = stCorrupt.file.Truncate(1)

	if _, err := stCorrupt.All(); err == nil {
		t.Error("expected decode error on truncated msgpack file")
	}

	// 4. Erreur de Flush dans Each lorsque le descripteur OS est déjà fermé
	stClosedOS, err := NewTempFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	_ = stClosedOS.Append([]Item{{"k": "v"}})
	_ = stClosedOS.file.Close()
	if err := stClosedOS.Each(func(_ Item) error { return nil }); err == nil {
		t.Error("expected flush error on Each when underlying os.File is closed")
	}

	// 5. Erreurs Seek (SeekStart & SeekEnd dans Each, SeekStart dans Replace) et Truncate
	origCreate := createTempFile
	origRemove := removeTempFile
	t.Cleanup(func() {
		createTempFile = origCreate
		removeTempFile = origRemove
	})

	// 5a. SeekStart dans Each échoue (1er appel Seek)
	ff1 := &faultTempFile{seekErrAt: 1}
	createTempFile = func(_, _ string) (tempStorageFile, error) { return ff1, nil }
	s1, _ := NewTempFileStore("")
	_ = s1.Append([]Item{{"k": "v"}})
	if err := s1.Each(func(_ Item) error { return nil }); err == nil || !strings.Contains(err.Error(), "seek temp msgpack store") {
		t.Errorf("expected seek start error in Each, got: %v", err)
	}

	// 5b. SeekEnd dans Each échoue (2e appel Seek après lecture complète)
	ff2 := &faultTempFile{seekErrAt: 2}
	createTempFile = func(_, _ string) (tempStorageFile, error) { return ff2, nil }
	s2, _ := NewTempFileStore("")
	_ = s2.Append([]Item{{"k": "v"}})
	if err := s2.Each(func(_ Item) error { return nil }); err == nil || !strings.Contains(err.Error(), "seek end temp msgpack store") {
		t.Errorf("expected seek end error in Each, got: %v", err)
	}

	// 5c. Truncate puis SeekStart dans Replace échouent
	ff3 := &faultTempFile{truncateErr: errors.New("simulated truncate error")}
	createTempFile = func(_, _ string) (tempStorageFile, error) { return ff3, nil }
	s3, _ := NewTempFileStore("")
	if err := s3.Replace([]Item{{"k": "v"}}); err == nil || !strings.Contains(err.Error(), "truncate temp msgpack store") {
		t.Errorf("expected truncate error in Replace, got: %v", err)
	}

	ff4 := &faultTempFile{seekErrAt: 1}
	createTempFile = func(_, _ string) (tempStorageFile, error) { return ff4, nil }
	s4, _ := NewTempFileStore("")
	if err := s4.Replace([]Item{{"k": "v"}}); err == nil || !strings.Contains(err.Error(), "seek start temp msgpack store") {
		t.Errorf("expected seek start error in Replace, got: %v", err)
	}

	// 5d. Erreur de Flush, Close et os.Remove dans Close()
	ff5 := &faultTempFile{
		writeErr: errors.New("simulated flush error"),
		closeErr: errors.New("simulated close error"),
	}
	createTempFile = func(_, _ string) (tempStorageFile, error) { return ff5, nil }
	removeTempFile = func(_ string) error { return errors.New("simulated remove error") }
	s5, _ := NewTempFileStore("")
	_ = s5.Append([]Item{{"k": "v"}})
	if err := s5.Close(); err == nil || !strings.Contains(err.Error(), "simulated flush error") {
		t.Errorf("expected flush/close/remove errors in Close, got: %v", err)
	}
}

func TestTempFileStoreKeepFile(t *testing.T) {
	tmpDir := t.TempDir()
	st, err := NewTempFileStore(tmpDir)
	if err != nil {
		t.Fatalf("NewTempFileStore failed: %v", err)
	}
	st.SetKeepFile(true)
	_ = st.Append([]Item{{"id": 1}})

	tempPath := st.Path()
	if err := st.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if _, err := os.Stat(tempPath); err != nil {
		t.Errorf("expected temp file %s to be kept when SetKeepFile(true): %v", tempPath, err)
	}
}

func TestTempFileStoreInvalidDir(t *testing.T) {
	_, err := NewTempFileStore(filepath.Join(t.TempDir(), "nonexistent_subdir"))
	if err == nil {
		t.Error("expected error when tempDir does not exist")
	}
}
