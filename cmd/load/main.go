package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	url := flag.String("url", "http://localhost:8080/unique", "request URL")
	workers := flag.Int("workers", 8, "number of workers")
	duration := flag.Duration("duration", 15*time.Second, "test duration")
	flag.Parse()

	numbers := make([]int, 10000)
	for i := range numbers {
		numbers[i] = i % 1000
	}
	body, err := json.Marshal(map[string]any{"numbers": numbers})
	if err != nil {
		panic(err)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(*duration)
	var requests atomic.Uint64
	var failed atomic.Uint64
	var wg sync.WaitGroup

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(deadline) {
				resp, err := client.Post(*url, "application/json", bytes.NewReader(body))
				if err != nil {
					failed.Add(1)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				requests.Add(1)
			}
		}()
	}

	wg.Wait()
	fmt.Printf("requests: %d, failed: %d\n", requests.Load(), failed.Load())
}
