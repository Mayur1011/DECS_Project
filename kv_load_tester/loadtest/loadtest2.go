package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	latency time.Duration
	ok      bool
}

var (
	urlFlag      = flag.String("url", "http://localhost:8080", "base URL of server (no trailing slash)")
	clientsFlag  = flag.Int("clients", 50, "number of concurrent clients (goroutines)")
	durationFlag = flag.Duration("duration", 60*time.Second, "duration of the load test, e.g., 5m, 30s")
	workloadFlag = flag.String("workload", "cpu", "workload: cpu | io-write | io-read-unique")
	seedFlag     = flag.Int("seed", 0, "number of keys to seed before test (useful for cpu workload)")
	thinkFlag    = flag.Duration("think", 0, "think time between requests per client (can be 0)")
	timeoutFlag  = flag.Duration("timeout", 5*time.Second, "http client timeout per request")
)

var httpClient *http.Client

func init() {
	rand.Seed(time.Now().UnixNano())
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 1000,
		IdleConnTimeout:     90 * time.Second,
	}
	httpClient = &http.Client{
		Timeout:   *timeoutFlag,
		Transport: transport,
	}
}

func Start_loadtest2() {
	flag.Parse()
	// re-init http client after parsing flags because timeoutFlag may change
	httpClient = &http.Client{Timeout: *timeoutFlag}

	baseURL := strings.TrimRight(*urlFlag, "/")

	log.Printf("Load generator starting. server=%s clients=%d duration=%s workload=%s seed=%d",
		baseURL, *clientsFlag, durationFlag.String(), *workloadFlag, *seedFlag)

	// Optional seed
	if *seedFlag > 0 {
		log.Printf("Seeding %d keys...", *seedFlag)
		if err := seedKeys(baseURL, *seedFlag); err != nil {
			log.Fatalf("Seed failed: %v", err)
		}
		log.Printf("Seeding done.")
	}

	// Metrics channels + aggregator
	resultsCh := make(chan result, 100000)
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), *durationFlag)
	defer cancel()

	start := time.Now()
	// launch clients
	for i := 0; i < *clientsFlag; i++ {
		wg.Add(1)
		go clientLoop(ctx, &wg, i, baseURL, *workloadFlag, resultsCh)
	}

	// collector goroutine
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	// gather results
	var latencies []time.Duration
	var successCount uint64
	var failCount uint64

	for r := range resultsCh {
		latencies = append(latencies, r.latency)
		if r.ok {
			atomic.AddUint64(&successCount, 1)
		} else {
			atomic.AddUint64(&failCount, 1)
		}
	}

	elapsed := time.Since(start)
	totalReqs := atomic.LoadUint64(&successCount) + atomic.LoadUint64(&failCount)
	successes := atomic.LoadUint64(&successCount)
	failures := atomic.LoadUint64(&failCount)

	throughput := float64(successes) / elapsed.Seconds()

	// compute latency stats
	var avgLatency float64
	var p50, p90, p95 float64
	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		var sum time.Duration
		for _, lt := range latencies {
			sum += lt
		}
		avgLatency = float64(sum.Nanoseconds()) / float64(len(latencies)) / 1e6 // ms
		p50 = float64(percentile(latencies, 50).Milliseconds())
		p90 = float64(percentile(latencies, 90).Milliseconds())
		p95 = float64(percentile(latencies, 95).Milliseconds())
	}

	fmt.Println("--------------------------------------------------")
	fmt.Printf("Test duration: %s\n", elapsed)
	fmt.Printf("Total requests (incl failed): %d\n", totalReqs)
	fmt.Printf("Successful requests: %d\n", successes)
	fmt.Printf("Failed requests: %d\n", failures)
	fmt.Printf("Throughput (successful req/s): %.2f\n", throughput)
	if len(latencies) > 0 {
		fmt.Printf("Average latency (ms): %.3f\n", avgLatency)
		fmt.Printf("P50 (ms): %.1f  P90 (ms): %.1f  P95 (ms): %.1f\n", p50, p90, p95)
	} else {
		fmt.Println("No latency samples collected.")
	}
	fmt.Println("--------------------------------------------------")
}

// clientLoop implements closed-loop client behaviour.
func clientLoop(ctx context.Context, wg *sync.WaitGroup, id int, baseURL, workload string, resultsCh chan<- result) {
	defer wg.Done()
	localCounter := 0
	// For cpu (get-popular), we use a small keyspace
	popularKeys := make([]string, 0)
	if workload == "cpu" {
		n := 10 // default popular set size
		for i := 0; i < n; i++ {
			popularKeys = append(popularKeys, fmt.Sprintf("popular-%d", i))
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		default:
			start := time.Now()
			var ok bool
			switch workload {
			case "cpu":
				// repeated reads from a small key set -> cache hits -> CPU/memory bound on server
				key := popularKeys[rand.Intn(len(popularKeys))]
				ok = doGet(baseURL, key)
			case "io-write":
				// Writes: unique keys each time -> DB write bound
				key := fmt.Sprintf("put-%d-%d", id, atomic.AddUint64(&uniqueCounter, 1))
				val := randomValue(512) // ~512 bytes value
				ok = doPost(baseURL, key, val)
			case "io-read-unique":
				// Reads with unique keys that will cause DB read (cache miss)
				key := fmt.Sprintf("read-unique-%d-%d", id, atomic.AddUint64(&uniqueCounter, 1))
				// assume key doesn't exist, this will hit DB path
				ok = doGet(baseURL, key)
			default:
				// default fallback to cpu pattern
				key := fmt.Sprintf("popular-%d", rand.Intn(10))
				ok = doGet(baseURL, key)
			}
			lat := time.Since(start)
			resultsCh <- result{latency: lat, ok: ok}
			localCounter++
			if *thinkFlag > 0 {
				time.Sleep(*thinkFlag)
			}
		}
	}
}

var uniqueCounter uint64 = 0

// doGet performs GET /kv-get/{key}. Returns true if 2xx returned.
func doGet(baseURL, key string) bool {
	url := fmt.Sprintf("%s/kv-get/%s", baseURL, key)
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Accept", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true
	}
	return false
}

// doPost performs POST /kv-post with JSON payload.
func doPost(baseURL, key, value string) bool {
	url := fmt.Sprintf("%s/kv-post", baseURL)
	payload := RequestPayload{Key: key, Value: value}
	jb, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(jb))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// seedKeys inserts N keys into the server using POST /kv-post.
// Keys for 'cpu' popular set will be named popular-0 ... popular-(N-1)
func seedKeys(baseURL string, n int) error {
	client := &http.Client{Timeout: 10 * time.Second}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("popular-%d", i)
		val := randomValue(1024) // 1KB payload for seed
		payload := RequestPayload{Key: key, Value: val}
		jb, _ := json.Marshal(payload)
		url := fmt.Sprintf("%s/kv-post", baseURL)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(jb))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("seed POST error: %w", err)
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("seed POST returned status %d", resp.StatusCode)
		}
	}
	return nil
}

// randomValue creates a pseudo-random string of approx size bytes.
func randomValue(size int) string {
	var b strings.Builder
	for b.Len() < size {
		b.WriteString(strconv.FormatInt(rand.Int63(), 16))
	}
	return b.String()[:size]
}

// percentile returns the duration at pth percentile (p in [0,100]).
func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := (p * len(sorted)) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
