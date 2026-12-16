package store

import (
	"fmt"
	"os"
	"runtime"
)

// Item représente un enregistrement pivot générique
type Item map[string]any

// Store abstrait le stockage intermédiaire (RAM en V1, TempFileStore MessagePack en V2)
type Store interface {
	Append(items []Item) error
	All() ([]Item, error)
	Replace(items []Item) error
	Close() error
}

type MemoryStore struct {
	items           []Item
	memoryThreshold uint64
}

func NewMemoryStore(maxMemoryBytes uint64) *MemoryStore {
	// Seuil de bascule fixé à 70 % du budget alloué
	threshold := uint64(float64(maxMemoryBytes) * 0.70)
	return &MemoryStore{
		items:           make([]Item, 0),
		memoryThreshold: threshold,
	}
}

// CheckFileMemory applique la formule : HeapAlloc + (S * 5)
func (s *MemoryStore) CheckFileMemory(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	estimatedNeed := uint64(info.Size()) * 5
	if s.memoryThreshold > 0 && (m.HeapAlloc+estimatedNeed) > s.memoryThreshold {
		return fmt.Errorf("memory threshold exceeded for %s (estimated: %d Mo, threshold: %d Mo)",
			filePath, (m.HeapAlloc+estimatedNeed)/(1024*1024), s.memoryThreshold/(1024*1024))
	}
	return nil
}

func (s *MemoryStore) Append(items []Item) error {
	s.items = append(s.items, items...)
	return nil
}

func (s *MemoryStore) All() ([]Item, error) {
	return s.items, nil
}

func (s *MemoryStore) Replace(items []Item) error {
	s.items = items
	return nil
}

func (s *MemoryStore) Close() error {
	s.items = nil
	return nil
}
