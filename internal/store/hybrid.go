package store

import (
	"fmt"
	"os"
	"runtime"
)

// estimatedBytesPerItem estime l'empreinte moyenne d'un Item map[string]any en RAM lors du streaming.
const estimatedBytesPerItem uint64 = 512

// HybridStore privilégie la RAM via MemoryStore et bascule automatiquement sur TempFileStore
// lorsque l'empreinte mémoire estimée dépasse 70 % du budget alloué.
type HybridStore struct {
	mem      *MemoryStore
	disk     *TempFileStore
	tempDir  string
	keepFile bool
	onSpill  func(path string)
}

func NewHybridStore(maxMemoryBytes uint64) *HybridStore {
	return &HybridStore{
		mem: NewMemoryStore(maxMemoryBytes),
	}
}

// SetTempDir permet de surcharger le répertoire temporaire (utile dans les tests).
func (s *HybridStore) SetTempDir(dir string) {
	s.tempDir = dir
}

// SetKeepFile configure la conservation du fichier temporaire lors de Close().
func (s *HybridStore) SetKeepFile(keep bool) {
	s.keepFile = keep
	if s.disk != nil {
		s.disk.SetKeepFile(keep)
	}
}

// OnSpill enregistre un callback déclenché lors du passage de la RAM vers le disque.
func (s *HybridStore) OnSpill(fn func(path string)) {
	s.onSpill = fn
}

// Spilled indique si le store a basculé sur disque.
func (s *HybridStore) Spilled() bool {
	return s.disk != nil
}

// TempPath retourne le chemin du fichier .msgpack si le store est sur disque, sinon "".
func (s *HybridStore) TempPath() string {
	if s.disk == nil {
		return ""
	}
	return s.disk.Path()
}

// CheckMemory vérifie le budget RAM et déclenche un débordement disque si nécessaire.
func (s *HybridStore) CheckMemory(estimatedBytes uint64) error {
	if s.disk != nil {
		return nil
	}
	if err := s.mem.CheckMemory(estimatedBytes); err != nil {
		return s.spillToDisk()
	}
	return nil
}

// CheckFileMemory applique la formule HeapAlloc + (S * 5) et bascule sur disque au-delà de 70 %.
func (s *HybridStore) CheckFileMemory(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}
	if s.disk != nil {
		return nil
	}
	size := max(info.Size(), 0)
	estimatedNeed := uint64(size) * 5
	return s.CheckMemory(estimatedNeed)
}

func (s *HybridStore) spillToDisk() error {
	if s.disk != nil {
		return nil
	}

	diskStore, err := NewTempFileStore(s.tempDir)
	if err != nil {
		return fmt.Errorf("spill to disk failed: %w", err)
	}
	diskStore.SetKeepFile(s.keepFile)

	if s.mem != nil && len(s.mem.items) > 0 {
		if err := diskStore.Append(s.mem.items); err != nil {
			_ = diskStore.Close()
			return fmt.Errorf("flush memory items to disk failed: %w", err)
		}
	}

	s.disk = diskStore
	s.mem = nil
	runtime.GC()

	if s.onSpill != nil {
		s.onSpill(diskStore.Path())
	}
	return nil
}

func (s *HybridStore) Append(items []Item) error {
	if s.disk == nil && len(items) > 0 {
		if err := s.CheckMemory(uint64(len(items)) * estimatedBytesPerItem); err != nil {
			return err
		}
	}
	if s.disk != nil {
		return s.disk.Append(items)
	}
	return s.mem.Append(items)
}

func (s *HybridStore) All() ([]Item, error) {
	if s.disk != nil {
		return s.disk.All()
	}
	return s.mem.All()
}

func (s *HybridStore) Each(fn func(Item) error) error {
	if s.disk != nil {
		return s.disk.Each(fn)
	}
	return s.mem.Each(fn)
}

func (s *HybridStore) Replace(items []Item) error {
	if s.disk != nil {
		return s.disk.Replace(items)
	}
	return s.mem.Replace(items)
}

func (s *HybridStore) Len() int {
	if s.disk != nil {
		return s.disk.Len()
	}
	return s.mem.Len()
}

func (s *HybridStore) Close() error {
	if s.disk != nil {
		return s.disk.Close()
	}
	if s.mem != nil {
		return s.mem.Close()
	}
	return nil
}
