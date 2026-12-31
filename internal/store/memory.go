package store

import (
	"fmt"
	"os"
	"runtime/metrics"
)

const heapObjectsMetric = "/memory/classes/heap/objects:bytes"

func currentHeapObjectsBytes() uint64 {
	sample := [1]metrics.Sample{{Name: heapObjectsMetric}}
	metrics.Read(sample[:])
	if sample[0].Value.Kind() == metrics.KindUint64 {
		return sample[0].Value.Uint64()
	}
	return 0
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

// CheckMemory vérifie si l'allocation estimée fait dépasser le seuil de 70 % sans bloquer le runtime (zéro STW).
func (s *MemoryStore) CheckMemory(estimatedBytes uint64) error {
	if s.memoryThreshold == 0 {
		return nil
	}

	heapBytes := currentHeapObjectsBytes()
	if (heapBytes + estimatedBytes) > s.memoryThreshold {
		return fmt.Errorf("memory threshold exceeded (estimated: %d Mo, threshold: %d Mo)",
			(heapBytes+estimatedBytes)/(1024*1024), s.memoryThreshold/(1024*1024))
	}
	return nil
}

// CheckFileMemory applique la formule : HeapObjects + (S * 5)
func (s *MemoryStore) CheckFileMemory(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	size := max(info.Size(), 0)
	estimatedNeed := uint64(size) * 5
	if err := s.CheckMemory(estimatedNeed); err != nil {
		return fmt.Errorf("%s: %w", filePath, err)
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

func (s *MemoryStore) Each(fn func(Item) error) error {
	for _, item := range s.items {
		if err := fn(item); err != nil {
			return err
		}
	}
	return nil
}

func (s *MemoryStore) Replace(items []Item) error {
	s.items = items
	return nil
}

func (s *MemoryStore) Len() int {
	return len(s.items)
}

func (s *MemoryStore) Close() error {
	s.items = nil
	return nil
}
