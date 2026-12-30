# 1. Test immédiat avec les fichiers d'exemple fournis (et logs verbose montrant le streaming)
```bash
go run . run examples/streaming/config.yaml --dry-run -v
```

# 2. Test grandeur nature (200 000 lignes avec plafond RAM strict de 16 Mo -> débordement MessagePack + tri externe)
```bash
go run -tags=notin ./examples/streaming/cmd/generate .
go run . run examples/streaming/config.yaml --max-memory 16 -v
rm examples/streaming/data/events_bulk.jsonl
```