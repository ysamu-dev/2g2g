package store

// Item représente un enregistrement pivot générique.
type Item map[string]any

// Store abstrait le stockage intermédiaire (RAM, TempFileStore MessagePack, ou HybridStore).
type Store interface {
	Append(items []Item) error
	All() ([]Item, error)
	Each(fn func(Item) error) error
	Replace(items []Item) error
	Len() int
	Close() error
}
