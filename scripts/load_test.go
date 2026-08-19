package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	url := "http://localhost:8080/transfer"
	payload := []byte(`{"amount": 10, "recipient_account": "1234567890", "recipient_bank": "BCA"}`)

	concurrency := 50
	requestsPerWorker := 10

	var wg sync.WaitGroup
	wg.Add(concurrency)

	start := time.Now()
	successCount := 0
	failCount := 0
	var mu sync.Mutex

	fmt.Printf("Starting load test with %d concurrent workers, each sending %d requests...\n", concurrency, requestsPerWorker)

	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < requestsPerWorker; j++ {
				req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
				req.Header.Set("Content-Type", "application/json")
				
				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Do(req)
				
				mu.Lock()
				if err != nil {
					failCount++
				} else {
					if resp.StatusCode == http.StatusAccepted {
						successCount++
					} else {
						failCount++
					}
					resp.Body.Close()
				}
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start)
	
	fmt.Printf("Completed %d requests in %v\n", concurrency*requestsPerWorker, duration)
	fmt.Printf("Successful Requests: %d\n", successCount)
	fmt.Printf("Failed/Rejected Requests: %d\n", failCount)
	fmt.Printf("Requests per second: %.2f\n", float64(concurrency*requestsPerWorker)/duration.Seconds())
}
