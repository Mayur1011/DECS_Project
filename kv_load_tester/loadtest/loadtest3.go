package main

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"math/rand"
// 	"net/http"
// 	"os"
// 	"strconv"
// 	"sync"
// 	"sync/atomic"
// 	"time"
// )
//
// type LoadTestConfig struct {
// 	ServerURL      string
// 	NumThreads     int
// 	Duration       int // in seconds
// 	WorkloadType   string // "cpu_bound", "io_bound", "mixed"
// 	KeySpaceSize   int
// 	ValueSize      int
// 	ReadPercentage int // for mixed workload
// }
//
// type LoadTestResults struct {
// 	TotalRequests     int64
// 	SuccessfulReqs    int64
// 	FailedReqs        int64
// 	TotalDuration     time.Duration
// 	TotalResponseTime int64 // in nanoseconds
// 	Throughput        float64
// 	AvgResponseTime   float64 // in milliseconds
// }
//
// type LoadGenerator struct {
// 	config  LoadTestConfig
// 	results *LoadTestResults // Changed to pointer
// 	client  *http.Client
// }
//
// func NewLoadGenerator(config LoadTestConfig) *LoadGenerator {
// 	return &LoadGenerator{
// 		config: config,
// 		results: &LoadTestResults{ // Initialize the results struct
// 			TotalRequests:  0,
// 			SuccessfulReqs: 0,
// 			FailedReqs:     0,
// 		},
// 		client: &http.Client{
// 			Timeout: 30 * time.Second,
// 			Transport: &http.Transport{
// 				MaxIdleConns:        config.NumThreads,
// 				MaxIdleConnsPerHost: config.NumThreads,
// 				IdleConnTimeout:     90 * time.Second,
// 			},
// 		},
// 	}
// }
//
// func (lg *LoadGenerator) generateValue(size int) string {
// 	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
// 	result := make([]byte, size)
// 	for i := range result {
// 		result[i] = charset[rand.Intn(len(charset))]
// 	}
// 	return string(result)
// }
//
// func (lg *LoadGenerator) doPost(key, value string) (time.Duration, error) {
//     if lg == nil || lg.client == nil {
//         return 0, fmt.Errorf("load generator or client not initialized")
//     }
//
// 	payload := RequestPayload{Key: key, Value: value}
// 	jsonData, err := json.Marshal(payload)
// 	if err != nil {
// 		return 0, err
// 	}
//
// 	start := time.Now()
// 	resp, err := lg.client.Post(lg.config.ServerURL+"/kv-post", "application/json", bytes.NewBuffer(jsonData))
// 	duration := time.Since(start)
//
// 	if err != nil {
// 		return duration, err
// 	}
// 	defer resp.Body.Close()
//
// 	if resp.StatusCode != http.StatusCreated {
// 		return duration, fmt.Errorf("unexpected status: %d", resp.StatusCode)
// 	}
//
// 	return duration, nil
// }
//
// func (lg *LoadGenerator) doGet(key string) (time.Duration, error) {
//     if lg == nil || lg.client == nil {
//         return 0, fmt.Errorf("load generator or client not initialized")
//     }
//
// 	start := time.Now()
// 	resp, err := lg.client.Get(lg.config.ServerURL + "/kv-get/" + key)
// 	duration := time.Since(start)
//
// 	if err != nil {
// 		return duration, err
// 	}
// 	defer resp.Body.Close()
//
// 	if resp.StatusCode != http.StatusOK {
// 		return duration, fmt.Errorf("unexpected status: %d", resp.StatusCode)
// 	}
//
// 	// Parse response to ensure it's valid
// 	var response ResponsePayload
// 	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
// 		return duration, err
// 	}
//
// 	return duration, nil
// }
//
// func (lg *LoadGenerator) doDelete(key string) (time.Duration, error) {
//     if lg == nil || lg.client == nil {
//         return 0, fmt.Errorf("load generator or client not initialized")
//     }
//
// 	req, err := http.NewRequest("DELETE", lg.config.ServerURL+"/kv-delete/"+key, nil)
// 	if err != nil {
// 		return 0, err
// 	}
//
// 	start := time.Now()
// 	resp, err := lg.client.Do(req)
// 	duration := time.Since(start)
//
// 	if err != nil {
// 		return duration, err
// 	}
// 	defer resp.Body.Close()
//
// 	if resp.StatusCode != http.StatusOK {
// 		return duration, fmt.Errorf("unexpected status: %d", resp.StatusCode)
// 	}
//
// 	return duration, nil
// }
//
// func (lg *LoadGenerator) cpuBoundWorker(threadID int, wg *sync.WaitGroup, resultsChan chan<- time.Duration) {
// 	defer wg.Done()
//
// 	// For CPU-bound workload: Repeatedly access a small set of popular keys
// 	popularKeys := make([]string, 10)
// 	for i := 0; i < 10; i++ {
// 		popularKeys[i] = fmt.Sprintf("popular_key_%d_%d", threadID, i)
// 	}
//
// 	// Pre-populate the popular keys
// 	for _, key := range popularKeys {
// 		value := lg.generateValue(lg.config.ValueSize)
// 		_, err := lg.doPost(key, value)
// 		if err != nil {
// 			log.Printf("Thread %d: Failed to pre-populate key %s: %v", threadID, key, err)
// 		} else {
// 			log.Printf("Thread %d: Pre-populated key %s", threadID, key)
// 		}
// 	}
//
// 	endTime := time.Now().Add(time.Duration(lg.config.Duration) * time.Second)
// 	requestCount := 0
//
// 	for time.Now().Before(endTime) {
// 		// Choose a random popular key
// 		key := popularKeys[rand.Intn(len(popularKeys))]
//
// 		start := time.Now()
// 		_, err := lg.doGet(key)
// 		duration := time.Since(start)
//
// 		if err != nil {
// 			atomic.AddInt64(&lg.results.FailedReqs, 1)
// 			log.Printf("Thread %d: Failed GET for key %s: %v", threadID, key, err)
// 		} else {
// 			atomic.AddInt64(&lg.results.SuccessfulReqs, 1)
// 			resultsChan <- duration
// 		}
// 		atomic.AddInt64(&lg.results.TotalRequests, 1)
// 		requestCount++
// 	}
//
// 	log.Printf("Thread %d: Completed %d requests", threadID, requestCount)
// }
//
// func (lg *LoadGenerator) ioBoundWorker(threadID int, wg *sync.WaitGroup, resultsChan chan<- time.Duration) {
// 	defer wg.Done()
//
// 	endTime := time.Now().Add(time.Duration(lg.config.Duration) * time.Second)
// 	operationCounter := 0
// 	requestCount := 0
//
// 	for time.Now().Before(endTime) {
// 		// Generate unique keys to ensure cache misses and database access
// 		key := fmt.Sprintf("key_%d_%d_%d", threadID, time.Now().UnixNano(), operationCounter)
// 		value := lg.generateValue(lg.config.ValueSize)
//
// 		var duration time.Duration
// 		var err error
//
// 		// Mix of operations: 70% POST, 20% GET, 10% DELETE
// 		op := rand.Intn(100)
// 		switch {
// 		case op < 70: // POST operation
// 			duration, err = lg.doPost(key, value)
// 			if err != nil {
// 				log.Printf("Thread %d: Failed POST for key %s: %v", threadID, key, err)
// 			}
// 		case op < 90: // GET operation (will miss cache due to unique keys)
// 			duration, err = lg.doGet(key)
// 			if err != nil {
// 				log.Printf("Thread %d: Failed GET for key %s: %v", threadID, key, err)
// 			}
// 		default: // DELETE operation
// 			duration, err = lg.doDelete(key)
// 			if err != nil {
// 				log.Printf("Thread %d: Failed DELETE for key %s: %v", threadID, key, err)
// 			}
// 		}
//
// 		if err != nil {
// 			atomic.AddInt64(&lg.results.FailedReqs, 1)
// 		} else {
// 			atomic.AddInt64(&lg.results.SuccessfulReqs, 1)
// 			resultsChan <- duration
// 		}
// 		atomic.AddInt64(&lg.results.TotalRequests, 1)
// 		operationCounter++
// 		requestCount++
// 	}
//
// 	log.Printf("Thread %d: Completed %d requests", threadID, requestCount)
// }
//
// func (lg *LoadGenerator) mixedWorker(threadID int, wg *sync.WaitGroup, resultsChan chan<- time.Duration) {
// 	defer wg.Done()
//
// 	endTime := time.Now().Add(time.Duration(lg.config.Duration) * time.Second)
// 	operationCounter := 0
// 	requestCount := 0
//
// 	// Pre-populate some popular keys for cache hits
// 	popularKeys := make([]string, 5)
// 	for i := 0; i < 5; i++ {
// 		popularKeys[i] = fmt.Sprintf("popular_key_%d", i)
// 		value := lg.generateValue(lg.config.ValueSize)
// 		_, err := lg.doPost(popularKeys[i], value)
// 		if err != nil {
// 			log.Printf("Thread %d: Failed to pre-populate popular key %s: %v", threadID, popularKeys[i], err)
// 		}
// 	}
//
// 	for time.Now().Before(endTime) {
// 		var duration time.Duration
// 		var err error
//
// 		op := rand.Intn(100)
// 		if op < lg.config.ReadPercentage {
// 			// Read operation - mix of cache hits and misses
// 			if rand.Intn(100) < 30 { // 30% chance of cache hit
// 				key := popularKeys[rand.Intn(len(popularKeys))]
// 				duration, err = lg.doGet(key)
// 			} else { // 70% chance of cache miss
// 				key := fmt.Sprintf("unique_key_%d_%d", threadID, operationCounter)
// 				duration, err = lg.doGet(key)
// 			}
// 		} else {
// 			// Write operation
// 			key := fmt.Sprintf("key_%d_%d", threadID, operationCounter)
// 			value := lg.generateValue(lg.config.ValueSize)
// 			duration, err = lg.doPost(key, value)
// 		}
//
// 		if err != nil {
// 			atomic.AddInt64(&lg.results.FailedReqs, 1)
// 		} else {
// 			atomic.AddInt64(&lg.results.SuccessfulReqs, 1)
// 			resultsChan <- duration
// 		}
// 		atomic.AddInt64(&lg.results.TotalRequests, 1)
// 		operationCounter++
// 		requestCount++
// 	}
//
// 	log.Printf("Thread %d: Completed %d requests", threadID, requestCount)
// }
//
// func (lg *LoadGenerator) Run() LoadTestResults {
// 	startTime := time.Now()
//
// 	var wg sync.WaitGroup
// 	resultsChan := make(chan time.Duration, lg.config.NumThreads*1000)
//
// 	// Reset results
// 	atomic.StoreInt64(&lg.results.TotalRequests, 0)
// 	atomic.StoreInt64(&lg.results.SuccessfulReqs, 0)
// 	atomic.StoreInt64(&lg.results.FailedReqs, 0)
// 	atomic.StoreInt64(&lg.results.TotalResponseTime, 0)
//
// 	// Start response time aggregator
// 	var aggregatorWg sync.WaitGroup
// 	aggregatorWg.Add(1)
// 	go func() {
// 		defer aggregatorWg.Done()
// 		for duration := range resultsChan {
// 			atomic.AddInt64(&lg.results.TotalResponseTime, int64(duration))
// 		}
// 	}()
//
// 	// Start worker threads
// 	log.Printf("Starting load test with %d threads for %d seconds (workload: %s)", 
// 		lg.config.NumThreads, lg.config.Duration, lg.config.WorkloadType)
//
// 	for i := 0; i < lg.config.NumThreads; i++ {
// 		wg.Add(1)
// 		switch lg.config.WorkloadType {
// 		case "cpu_bound":
// 			go lg.cpuBoundWorker(i, &wg, resultsChan)
// 		case "io_bound":
// 			go lg.ioBoundWorker(i, &wg, resultsChan)
// 		case "mixed":
// 			go lg.mixedWorker(i, &wg, resultsChan)
// 		default:
// 			go lg.ioBoundWorker(i, &wg, resultsChan)
// 		}
// 	}
//
// 	// Wait for all workers to complete
// 	wg.Wait()
// 	close(resultsChan)
//
// 	// Wait for aggregator to complete
// 	aggregatorWg.Wait()
//
// 	lg.results.TotalDuration = time.Since(startTime)
//
// 	// Calculate final metrics
// 	successfulReqs := atomic.LoadInt64(&lg.results.SuccessfulReqs)
// 	totalDurationSec := lg.results.TotalDuration.Seconds()
//
// 	if successfulReqs > 0 && totalDurationSec > 0 {
// 		lg.results.Throughput = float64(successfulReqs) / totalDurationSec
// 		totalResponseTime := time.Duration(atomic.LoadInt64(&lg.results.TotalResponseTime))
// 		lg.results.AvgResponseTime = float64(totalResponseTime/time.Microsecond) / float64(successfulReqs)
// 	}
//
// 	return *lg.results
// }
//
// func (lg *LoadGenerator) PrintResults() {
// 	results := lg.results
// 	fmt.Println("\n=== LOAD TEST RESULTS ===")
// 	fmt.Printf("Workload Type:      %s\n", lg.config.WorkloadType)
// 	fmt.Printf("Total Duration:     %.2f seconds\n", results.TotalDuration.Seconds())
// 	fmt.Printf("Total Requests:     %d\n", results.TotalRequests)
// 	fmt.Printf("Successful Reqs:    %d\n", results.SuccessfulReqs)
// 	fmt.Printf("Failed Reqs:        %d\n", results.FailedReqs)
// 	fmt.Printf("Throughput:         %.2f req/sec\n", results.Throughput)
// 	fmt.Printf("Avg Response Time:  %.2f ms\n", results.AvgResponseTime/1000) // Convert microseconds to milliseconds
// 	fmt.Printf("Error Rate:         %.2f%%\n", 
// 		float64(results.FailedReqs)/float64(results.TotalRequests)*100)
// }
//
// func Start_loadtest3() {
// 	if len(os.Args) < 6 {
// 		fmt.Printf("Usage: %s <server_url> <num_threads> <duration_sec> <workload_type> <value_size>\n", os.Args[0])
// 		fmt.Println("  workload_type: cpu_bound, io_bound, or mixed")
// 		fmt.Println("  Example: go run load_generator.go http://localhost:8080 50 60 cpu_bound 1024")
// 		os.Exit(1)
// 	}
//
// 	serverURL := os.Args[1]
// 	numThreads, err := strconv.Atoi(os.Args[2])
// 	if err != nil {
// 		log.Fatal("Invalid number of threads:", err)
// 	}
//
// 	duration, err := strconv.Atoi(os.Args[3])
// 	if err != nil {
// 		log.Fatal("Invalid duration:", err)
// 	}
//
// 	workloadType := os.Args[4]
// 	if workloadType != "cpu_bound" && workloadType != "io_bound" && workloadType != "mixed" {
// 		log.Fatal("Workload type must be: cpu_bound, io_bound, or mixed")
// 	}
//
// 	valueSize, err := strconv.Atoi(os.Args[5])
// 	if err != nil {
// 		log.Fatal("Invalid value size:", err)
// 	}
//
// 	config := LoadTestConfig{
// 		ServerURL:      serverURL,
// 		NumThreads:     numThreads,
// 		Duration:       duration,
// 		WorkloadType:   workloadType,
// 		KeySpaceSize:   10000,
// 		ValueSize:      valueSize,
// 		ReadPercentage: 80, // For mixed workload
// 	}
//
// 	// Seed random number generator
// 	rand.Seed(time.Now().UnixNano())
//
// 	loadGen := NewLoadGenerator(config)
//
// 	// Test connection first
// 	log.Println("Testing connection to server...")
// 	testValue := loadGen.generateValue(10)
// 	_, testErr := loadGen.doPost("test_key", testValue)
// 	if testErr != nil {
// 		log.Printf("Warning: Initial connection test failed: %v", testErr)
// 		log.Println("Continuing with load test anyway...")
// 	} else {
// 		log.Println("Connection test successful!")
// 	}
//
// 	results := loadGen.Run()
// 	loadGen.PrintResults()
//
// 	// Exit with error code if failure rate is too high
// 	if float64(results.FailedReqs)/float64(results.TotalRequests) > 0.1 {
// 		os.Exit(1)
// 	}
// }
//
