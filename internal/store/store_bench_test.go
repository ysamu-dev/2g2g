package store

import (
	"fmt"
	"testing"
)

// generateBenchItems crée un jeu de données réaliste représentatif d'un pipeline ETL.
func generateBenchItems(n int) []Item {
	items := make([]Item, n)
	for i := range n {
		items[i] = Item{
			"id":       i,
			"name":     fmt.Sprintf("User_%d", i),
			"email":    fmt.Sprintf("user_%d@example.com", i),
			"role":     "member",
			"active":   i%2 == 0,
			"score":    float64(i%100) * 1.25,
			"tags":     []any{"go", "etl", "benchmark"},
			"metadata": map[string]any{"region": "eu-west", "tier": 2},
		}
	}
	return items
}

func BenchmarkStore_Append(b *testing.B) {
	sizes := []int{1_000, 10_000, 50_000}

	for _, size := range sizes {
		items := generateBenchItems(size)

		b.Run(fmt.Sprintf("MemoryStore/%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				s := NewMemoryStore(0)
				if err := s.Append(items); err != nil {
					b.Fatal(err)
				}
				_ = s.Close()
			}
		})

		b.Run(fmt.Sprintf("TempFileStore/%d", size), func(b *testing.B) {
			tempDir := b.TempDir()
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				s, err := NewTempFileStore(tempDir)
				if err != nil {
					b.Fatal(err)
				}
				if err := s.Append(items); err != nil {
					b.Fatal(err)
				}
				if err := s.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkStore_Each(b *testing.B) {
	sizes := []int{1_000, 10_000, 50_000}

	for _, size := range sizes {
		items := generateBenchItems(size)

		b.Run(fmt.Sprintf("MemoryStore/%d", size), func(b *testing.B) {
			s := NewMemoryStore(0)
			if err := s.Append(items); err != nil {
				b.Fatal(err)
			}
			defer func() { _ = s.Close() }()

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				count := 0
				err := s.Each(func(item Item) error {
					count++
					return nil
				})
				if err != nil || count != size {
					b.Fatalf("unexpected error or count: %v / %d", err, count)
				}
			}
		})

		b.Run(fmt.Sprintf("TempFileStore/%d", size), func(b *testing.B) {
			s, err := NewTempFileStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			if err := s.Append(items); err != nil {
				b.Fatal(err)
			}
			defer func() { _ = s.Close() }()

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				count := 0
				err := s.Each(func(item Item) error {
					count++
					return nil
				})
				if err != nil || count != size {
					b.Fatalf("unexpected error or count: %v / %d", err, count)
				}
			}
		})
	}
}

func BenchmarkStore_All(b *testing.B) {
	sizes := []int{1_000, 10_000}

	for _, size := range sizes {
		items := generateBenchItems(size)

		b.Run(fmt.Sprintf("TempFileStore/%d", size), func(b *testing.B) {
			s, err := NewTempFileStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			if err := s.Append(items); err != nil {
				b.Fatal(err)
			}
			defer func() { _ = s.Close() }()

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				res, err := s.All()
				if err != nil || len(res) != size {
					b.Fatalf("unexpected error or len: %v / %d", err, len(res))
				}
			}
		})
	}
}

// BenchmarkHybridStore_Spillover isole le coût de la migration RAM -> Disque au franchissement des 70%.
func BenchmarkHybridStore_Spillover(b *testing.B) {
	sizes := []int{5_000, 25_000}

	for _, size := range sizes {
		items := generateBenchItems(size)

		b.Run(fmt.Sprintf("Items_%d", size), func(b *testing.B) {
			tempDir := b.TempDir()
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				// Budget de 10 Mo : suffisant pour charger les items en RAM avant de déclencher le spill
				hs := NewHybridStore(10 * 1024 * 1024)
				hs.SetTempDir(tempDir)
				if err := hs.Append(items); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()

				// Simule une nouvelle source volumineuse (ex: 50 Mo) qui fait dépasser le seuil de 70%
				if err := hs.CheckMemory(50 * 1024 * 1024); err != nil {
					b.Fatal(err)
				}

				b.StopTimer()
				if !hs.Spilled() {
					b.Fatal("expected HybridStore to spill to disk")
				}
				_ = hs.Close()
			}
		})
	}
}
