package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	targetURL := flag.String("url", "http://127.0.0.1:8080/healthz", "target URL")
	method := flag.String("method", "GET", "HTTP method")
	bodyStr := flag.String("body", "", "request JSON body")
	headerStr := flag.String("header", "", "extra header in Key:Value format")
	concurrency := flag.Int("c", 50, "concurrent workers")
	duration := flag.Duration("d", 5*time.Second, "test duration")
	flag.Parse()

	transport := &http.Transport{
		MaxIdleConns:        *concurrency * 2,
		MaxIdleConnsPerHost: *concurrency * 2,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	var hdrKey, hdrVal string
	if *headerStr != "" {
		if parts := strings.SplitN(*headerStr, ":", 2); len(parts) == 2 {
			hdrKey = strings.TrimSpace(parts[0])
			hdrVal = strings.TrimSpace(parts[1])
		}
	}

	bodyBytes := []byte(*bodyStr)
	stopAt := time.Now().Add(*duration)

	var (
		totalReqs  atomic.Int64
		okReqs     atomic.Int64
		errReqs    atomic.Int64
		latMu      sync.Mutex
		latencies  = make([]time.Duration, 0, 50000)
		wg         sync.WaitGroup
	)

	start := time.Now()
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localLat := make([]time.Duration, 0, 2000)
			for time.Now().Before(stopAt) {
				reqStart := time.Now()
				var reader io.Reader
				if len(bodyBytes) > 0 {
					reader = bytes.NewReader(bodyBytes)
				}
				req, err := http.NewRequest(*method, *targetURL, reader)
				if err != nil {
					errReqs.Add(1)
					continue
				}
				if len(bodyBytes) > 0 {
					req.Header.Set("Content-Type", "application/json")
				}
				if hdrKey != "" {
					req.Header.Set(hdrKey, hdrVal)
				}

				resp, err := client.Do(req)
				lat := time.Since(reqStart)
				totalReqs.Add(1)
				if err != nil {
					errReqs.Add(1)
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					okReqs.Add(1)
					localLat = append(localLat, lat)
				} else {
					errReqs.Add(1)
				}
			}
			latMu.Lock()
			latencies = append(latencies, localLat...)
			latMu.Unlock()
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	pct := func(p float64) time.Duration {
		if len(latencies) == 0 {
			return 0
		}
		idx := int(float64(len(latencies)-1) * p)
		return latencies[idx]
	}

	total := totalReqs.Load()
	qps := float64(total) / elapsed.Seconds()
	fmt.Printf("Target      : %s %s\n", *method, *targetURL)
	fmt.Printf("Concurrency : %d | Duration: %.2fs\n", *concurrency, elapsed.Seconds())
	fmt.Printf("Requests    : total=%d ok=%d err=%d\n", total, okReqs.Load(), errReqs.Load())
	fmt.Printf("Throughput  : %.1f QPS\n", qps)
	fmt.Printf("Latency     : P50=%v | P95=%v | P99=%v | Max=%v\n",
		pct(0.50).Round(100*time.Microsecond),
		pct(0.95).Round(100*time.Microsecond),
		pct(0.99).Round(100*time.Microsecond),
		pct(1.00).Round(100*time.Microsecond),
	)
}
