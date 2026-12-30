//go:build notin

package main

import (
	"bufio"
	"fmt"
	"os"
)

const filepath = "examples/streaming/data/events_bulk.jsonl"

func main() {
	const rows = 200_000
	statuses := []string{"completed", "completed", "pending", "cancelled"}
	regions := []string{"EU-WEST", "EU-CENTRAL", "US-EAST", "AP-SOUTH"}

	f, err := os.Create(filepath)
	if err != nil {
		panic(err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	bw := bufio.NewWriterSize(f, 256*1024)
	for i := range rows {
		fmt.Fprintf(bw, `{"event_id": "BULK-%06d", "customer_email": "user%d@example.com", "status": "%s", "amount": %.2f, "priority": %d, "region": "%s", "internal_token": "secret_%d"}`+"\n",
			i, i, statuses[i%len(statuses)], float64(10+(i%500)), (i%5)+1, regions[i%len(regions)], i)
	}
	if err := bw.Flush(); err != nil {
		panic(err)
	}
	fmt.Printf("✅ %d enregistrements générés dans %s\n", rows, filepath)
}
