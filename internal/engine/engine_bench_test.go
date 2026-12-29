package engine

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/config"
)

// benchPipeline retourne un pipeline représentatif sollicitant les 3 niveaux d'exécution
// (expressions ligne à ligne, confidentialité, et tri global).
func benchPipeline() []config.StepConfig {
	return []config.StepConfig{
		{
			Action: "filter",
			Params: map[string]any{
				"condition": "active == true && score >= 25.0",
			},
		},
		{
			Action: "compute",
			Params: map[string]any{
				"field":      "total_ttc",
				"expression": "price * 1.2",
			},
		},
		{
			Action: "mask",
			Params: map[string]any{
				"fields":      []any{"email"},
				"replacement": "***",
				"keep_last":   4,
			},
		},
		{
			Action: "sort",
			Params: map[string]any{
				"by": []any{"score:desc", "id:asc"},
			},
		},
	}
}

// setupManySmallFiles génère numFiles petits fichiers (alternance JSON et CSV) de itemsPerFile lignes.
func setupManySmallFiles(b *testing.B, dir string, numFiles, itemsPerFile int) string {
	b.Helper()

	for f := range numFiles {
		if f%2 == 0 {
			// Petit fichier JSON
			var sb strings.Builder
			sb.WriteString("[\n")
			for i := range itemsPerFile {
				id := f*itemsPerFile + i
				if i > 0 {
					sb.WriteString(",\n")
				}
				fmt.Fprintf(&sb, `  {"id": %d, "name": "User_%d", "email": "user%d@example.com", "active": %t, "score": %.2f, "price": %.2f}`,
					id, id, id, id%2 == 0, float64(id%100), float64(10+(id%50)))
			}
			sb.WriteString("\n]")
			path := filepath.Join(dir, fmt.Sprintf("batch_%03d.json", f))
			if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
				b.Fatal(err)
			}
		} else {
			// Petit fichier CSV
			var sb strings.Builder
			sb.WriteString("id,name,email,active,score,price\n")
			for i := range itemsPerFile {
				id := f*itemsPerFile + i
				fmt.Fprintf(&sb, "%d,User_%d,user%d@example.com,%t,%.2f,%.2f\n",
					id, id, id, id%2 == 0, float64(id%100), float64(10+(id%50)))
			}
			path := filepath.Join(dir, fmt.Sprintf("batch_%03d.csv", f))
			if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
				b.Fatal(err)
			}
		}
	}

	return filepath.Join(dir, "batch_*.*")
}

// setupFewLargeFiles génère numFiles fichiers volumineux au format JSONL.
func setupFewLargeFiles(b *testing.B, dir string, numFiles, itemsPerFile int) string {
	b.Helper()

	for f := range numFiles {
		var sb strings.Builder
		for i := range itemsPerFile {
			id := f*itemsPerFile + i
			fmt.Fprintf(&sb, `{"id": %d, "name": "Customer_%d", "email": "customer%d@corp.io", "active": %t, "score": %.2f, "price": %.2f, "department": "engineering"}`+"\n",
				id, id, id, id%3 != 0, float64(id%100), float64(25+(id%200)))
		}
		path := filepath.Join(dir, fmt.Sprintf("large_%02d.jsonl", f))
		if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
			b.Fatal(err)
		}
	}

	return filepath.Join(dir, "large_*.jsonl")
}

// BenchmarkEngine_ManySmallFiles mesure l'ingestion et le pipeline sur 200 petits fichiers (10 000 items au total).
func BenchmarkEngine_ManySmallFiles(b *testing.B) {
	srcDir := b.TempDir()
	outDir := b.TempDir()

	globPattern := setupManySmallFiles(b, srcDir, 200, 50)
	outFile := filepath.Join(outDir, "merged_small.json")

	cfg := &config.Config{
		OnError: "strict",
		From: config.FromConfig{
			Files: []string{globPattern},
		},
		To: config.ToConfig{
			File:      outFile,
			Aggregate: "append",
			Pipeline:  benchPipeline(),
		},
	}

	opts := Options{
		MaxMemory: 256 * 1024 * 1024, // 256 Mo (exécution 100 % RAM)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := Run(cfg, opts); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEngine_FewLargeFiles compare l'exécution sur 3 gros fichiers (60 000 items au total)
// en mode 100 % RAM vs débordement disque automatique (HybridStore -> MessagePack).
func BenchmarkEngine_FewLargeFiles(b *testing.B) {
	srcDir := b.TempDir()
	outDir := b.TempDir()

	// 3 fichiers JSONL de 20 000 lignes chacun (~9 Mo au total sur disque, ~45 Mo estimés en RAM avec facteur 5x)
	globPattern := setupFewLargeFiles(b, srcDir, 3, 20_000)

	cases := []struct {
		name      string
		maxMemory uint64
	}{
		{
			name:      "InMemory_256MB",
			maxMemory: 256 * 1024 * 1024, // Budget large : reste intégralement en RAM
		},
		{
			name:      "SpillToDisk_15MB",
			maxMemory: 15 * 1024 * 1024, // Budget contraint : seuil 70 % (~10.5 Mo) franchi -> bascule MessagePack
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			outFile := filepath.Join(outDir, fmt.Sprintf("merged_%s.jsonl", tc.name))
			cfg := &config.Config{
				OnError: "strict",
				From: config.FromConfig{
					Files: []string{globPattern},
				},
				To: config.ToConfig{
					File:      outFile,
					Aggregate: "append",
					Pipeline:  benchPipeline(),
				},
			}

			opts := Options{
				MaxMemory: tc.maxMemory,
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if err := Run(cfg, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// setupMassiveFilesStream génère en streaming disque (sans pic RAM) numFiles fichiers JSONL très volumineux.
func setupMassiveFilesStream(b *testing.B, dir string, numFiles, itemsPerFile int) string {
	b.Helper()

	for f := range numFiles {
		path := filepath.Join(dir, fmt.Sprintf("massive_%02d.jsonl", f))
		file, err := os.Create(path)
		if err != nil {
			b.Fatal(err)
		}

		bw := bufio.NewWriterSize(file, 256*1024)
		for i := range itemsPerFile {
			id := f*itemsPerFile + i
			if _, err := fmt.Fprintf(bw, `{"id": %d, "name": "Customer_%d", "email": "customer%d@corp.io", "active": %t, "score": %.2f, "price": %.2f, "department": "engineering"}`+"\n",
				id, id, id, id%3 != 0, float64(id%100), float64(25+(id%200))); err != nil {
				_ = file.Close()
				b.Fatal(err)
			}
		}

		if err := bw.Flush(); err != nil {
			_ = file.Close()
			b.Fatal(err)
		}
		if err := file.Close(); err != nil {
			b.Fatal(err)
		}
	}

	return filepath.Join(dir, "massive_*.jsonl")
}

// BenchmarkEngine_MassiveFiles mesure le comportement sur 2 fichiers de 1,5 million d'enregistrements (3 millions au total).
// À lancer avec : go test -run=^$ -bench=BenchmarkEngine_MassiveFiles -benchmem -benchtime=1x ./internal/engine/...
func BenchmarkEngine_MassiveFiles(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping massive 3M items benchmark in -short mode")
	}

	srcDir := b.TempDir()
	outDir := b.TempDir()

	// 2 fichiers JSONL de 1 500 000 lignes chacun = 3 000 000 items (~450 Mo sur disque)
	globPattern := setupMassiveFilesStream(b, srcDir, 2, 1_500_000)
	outFile := filepath.Join(outDir, "merged_massive.jsonl")

	cfg := &config.Config{
		OnError: "strict",
		From: config.FromConfig{
			Files: []string{globPattern},
		},
		To: config.ToConfig{
			File:      outFile,
			Aggregate: "append",
			Pipeline:  benchPipeline(),
		},
	}

	// 256 Mo (valeur par défaut CLI) : force le spillover vers MessagePack sur disque
	opts := Options{
		MaxMemory: 256 * 1024 * 1024,
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := Run(cfg, opts); err != nil {
			b.Fatal(err)
		}
	}
}
