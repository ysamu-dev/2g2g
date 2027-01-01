package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/vmihailenco/msgpack/v5"
)

// tempStorageFile abstrait *os.File pour permettre le test déterministe des erreurs I/O.
type tempStorageFile interface {
	io.ReadWriteSeeker
	Name() string
	Truncate(size int64) error
	Close() error
}

var (
	createTempFile = func(dir, pattern string) (tempStorageFile, error) {
		return os.CreateTemp(dir, pattern)
	}
	removeTempFile = os.Remove
)

// TempFileStore stocke les enregistrements en flux binaire MessagePack sur disque.
type TempFileStore struct {
	file     tempStorageFile
	writer   *bufio.Writer
	encoder  *msgpack.Encoder
	count    int
	keepFile bool
	closed   bool
}

// NewTempFileStore crée un fichier temporaire binaire MessagePack dans tempDir (ou os.TempDir() si vide).
func NewTempFileStore(tempDir string) (*TempFileStore, error) {
	f, err := createTempFile(tempDir, "2g2g-*.msgpack")
	if err != nil {
		return nil, fmt.Errorf("create temp msgpack store: %w", err)
	}

	bw := bufio.NewWriterSize(f, 64*1024)
	enc := msgpack.NewEncoder(bw)
	enc.SetCustomStructTag("msgpack")

	return &TempFileStore{
		file:    f,
		writer:  bw,
		encoder: enc,
	}, nil
}

// Path retourne le chemin absolu du fichier temporaire .msgpack.
func (s *TempFileStore) Path() string {
	if s == nil || s.file == nil {
		return ""
	}
	return s.file.Name()
}

// SetKeepFile indique si le fichier doit être conservé lors de Close() (utile pour --keep-temp / inspect).
func (s *TempFileStore) SetKeepFile(keep bool) {
	s.keepFile = keep
}

// CheckMemory est un no-op pour TempFileStore car les données sont déjà persistées sur disque.
func (s *TempFileStore) CheckMemory(_ uint64) error {
	return nil
}

func (s *TempFileStore) Append(items []Item) error {
	if s.closed {
		return errors.New("temp file store is closed")
	}
	for _, item := range items {
		if err := s.encoder.Encode(item); err != nil {
			return fmt.Errorf("encode msgpack item: %w", err)
		}
		s.count++
	}
	return nil
}

func (s *TempFileStore) Each(fn func(Item) error) error {
	if s.closed {
		return errors.New("temp file store is closed")
	}
	if s.count == 0 {
		return nil
	}

	if err := s.writer.Flush(); err != nil {
		return fmt.Errorf("flush temp msgpack store: %w", err)
	}

	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("seek temp msgpack store: %w", err)
	}

	br := bufio.NewReaderSize(s.file, 64*1024)
	dec := msgpack.NewDecoder(br)
	dec.SetMapDecoder(func(d *msgpack.Decoder) (any, error) {
		return d.DecodeMap()
	})

	for i := 0; i < s.count; i++ {
		var item Item
		if err := dec.Decode(&item); err != nil {
			return fmt.Errorf("decode msgpack item #%d: %w", i, err)
		}
		if err := fn(item); err != nil {
			return err
		}
	}

	if _, err := s.file.Seek(0, io.SeekEnd); err != nil {
		return fmt.Errorf("seek end temp msgpack store: %w", err)
	}
	s.writer.Reset(s.file)
	return nil
}

func (s *TempFileStore) All() ([]Item, error) {
	items := make([]Item, 0, s.count)
	err := s.Each(func(item Item) error {
		items = append(items, item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (s *TempFileStore) Replace(items []Item) error {
	if s.closed {
		return errors.New("temp file store is closed")
	}
	if err := s.file.Truncate(0); err != nil {
		return fmt.Errorf("truncate temp msgpack store: %w", err)
	}
	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("seek start temp msgpack store: %w", err)
	}
	s.writer.Reset(s.file)
	s.count = 0
	return s.Append(items)
}

func (s *TempFileStore) Len() int {
	return s.count
}

func (s *TempFileStore) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true

	var errs []error
	if s.writer != nil {
		if err := s.writer.Flush(); err != nil {
			errs = append(errs, err)
		}
	}
	if s.file != nil {
		name := s.file.Name()
		if err := s.file.Close(); err != nil {
			errs = append(errs, err)
		}
		if !s.keepFile && name != "" {
			if err := removeTempFile(name); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}
