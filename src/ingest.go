package main

import (
	"fmt"
	"log"
	"time"
)

// DataRecord represents a unit of human feedback data
type DataRecord struct {
	ID        string
	Content   string
	Timestamp int64
	Metadata  map[string]string
}

func ingestData(channel <-chan DataRecord) {
	for record := range channel {
		// Simulate high-throughput processing and NoSQL write
		// In a real scenario, this would use a MongoDB driver
		fmt.Printf("Ingesting record %s at %d\n", record.ID, record.Timestamp)
	}
}

func main() {
	fmt.Println("Starting High-Throughput Ingestion Service...")
	
	dataChannel := make(chan DataRecord, 1000)
	
	// Start worker pool
	for i := 0; i < 5; i++ {
		go ingestData(dataChannel)
	}

	// Simulate data stream
	go func() {
		for i := 0; i < 100; i++ {
			dataChannel <- DataRecord{
				ID:        fmt.Sprintf("rec-%d", i),
				Content:   "Sample human feedback data...",
				Timestamp: time.Now().Unix(),
			}
			time.Sleep(10 * time.Millisecond)
		}
		close(dataChannel)
	}()

	// Keep main alive for simulation
	time.Sleep(2 * time.Second)
	fmt.Println("Ingestion completed successfully.")
}
