// package main
//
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
// type RequestPayload struct {
// 	Key   string `json:"key"`
// 	Value string `json:"value"`
// }
//
// type ResponsePayload struct {
// 	Key    string `json:"key"`
// 	Value  string `json:"value"`
// 	Source string `json:"source"`
// }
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
// func main() {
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


package main

import (
	"sort"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
	"strings"
)

type RequestPayload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ResponsePayload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type Metrics struct {
	successfulRequests uint64
	failedRequests     uint64
	totalResponseTime  uint64 // in ms
	mutex              sync.Mutex
	responseTimes      []time.Duration
}

type WorkloadType string
const (
	WorkloadPutAll     WorkloadType = "put-all"
	WorkloadGetAll     WorkloadType = "get-all"
	WorkloadGetPopular WorkloadType = "get-popular"
	WorkloadMixed      WorkloadType = "mixed"
)

type LoadGenerator struct {
	serverURL         string
	numThreads        int
	durationSeconds   int
	workloadType      WorkloadType
	metrics           *Metrics
	httpClient        *http.Client
	stopChan          chan struct{}
	wg                sync.WaitGroup
	popularKeySetSize int
	valueSize         int
}

func NewLoadGenerator(serverURL string, numThreads int, duration int, workload WorkloadType, popularKeys int, valueSize int) *LoadGenerator {
	return &LoadGenerator{
		serverURL:         serverURL,
		numThreads:        numThreads,
		durationSeconds:   duration,
		workloadType:      workload,
		metrics:           &Metrics{responseTimes: make([]time.Duration, 0)},
		httpClient:        &http.Client{Timeout: 30 * time.Second},
		stopChan:          make(chan struct{}),
		popularKeySetSize: popularKeys,
		valueSize:         valueSize,
	}
}

func (lg *LoadGenerator) generateKey(threadID int, requestNum int) string {
	switch lg.workloadType {
	case WorkloadGetPopular:
		return fmt.Sprintf("popular_key_%d", requestNum%lg.popularKeySetSize)
	case WorkloadGetAll:
		return fmt.Sprintf("unique_key_t%d_r%d", threadID, requestNum)
	case WorkloadPutAll:
		return fmt.Sprintf("put_key_t%d_r%d", threadID, requestNum)
	case WorkloadMixed:
		if requestNum%3 == 0 {
			return fmt.Sprintf("popular_key_%d", requestNum%lg.popularKeySetSize)
		}
		return fmt.Sprintf("mixed_key_t%d_r%d", threadID, requestNum)
	default:
		return fmt.Sprintf("key_t%d_r%d", threadID, requestNum)
	}
}

func (lg *LoadGenerator) generateValue(size int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, size)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func (lg *LoadGenerator) sendPostRequest(key, value string) (time.Duration, error) {
	payload := RequestPayload{
		Key:   key,
		Value: value,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	startTime := time.Now()
	resp, err := lg.httpClient.Post(
		fmt.Sprintf("%s/kv-post", lg.serverURL),
		"application/json",
		bytes.NewBuffer(jsonData),
		)
	duration := time.Since(startTime)

	if err != nil {
		return duration, err
	}
	defer resp.Body.Close()

	// Read and discard body to reuse connection
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusCreated {
		return duration, fmt.Errorf("POST failed with status: %d", resp.StatusCode)
	}

	return duration, nil
}

// sendGetRequest retrieves a key-value pair
func (lg *LoadGenerator) sendGetRequest(key string) (time.Duration, error) {
	startTime := time.Now()
	resp, err := lg.httpClient.Get(fmt.Sprintf("%s/kv-get/%s", lg.serverURL, key))
	duration := time.Since(startTime)

	if err != nil {
		return duration, err
	}
	defer resp.Body.Close()

	// Read and discard body to reuse connection
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return duration, fmt.Errorf("GET failed with status: %d", resp.StatusCode)
	}

	return duration, nil
}

// sendDeleteRequest deletes a key-value pair
func (lg *LoadGenerator) sendDeleteRequest(key string) (time.Duration, error) {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/kv-delete/%s", lg.serverURL, key), nil)
	if err != nil {
		return 0, err
	}

	startTime := time.Now()
	resp, err := lg.httpClient.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		return duration, err
	}
	defer resp.Body.Close()

	// Read and discard body to reuse connection
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return duration, fmt.Errorf("DELETE failed with status: %d", resp.StatusCode)
	}

	return duration, nil
}

// recordMetrics updates performance metrics
func (lg *LoadGenerator) recordMetrics(duration time.Duration, success bool) {
	if success {
		atomic.AddUint64(&lg.metrics.successfulRequests, 1)
		atomic.AddUint64(&lg.metrics.totalResponseTime, uint64(duration.Milliseconds()))

		lg.metrics.mutex.Lock()
		lg.metrics.responseTimes = append(lg.metrics.responseTimes, duration)
		lg.metrics.mutex.Unlock()
	} else {
		atomic.AddUint64(&lg.metrics.failedRequests, 1)
	}
}

func (lg *LoadGenerator) workerThread(threadID int) {
	defer lg.wg.Done()

	request_num := 0
	rnd := rand.New(rand.NewSource(time.Now().UnixNano() + int64(threadID)))

	for {
		select {
		case <-lg.stopChan:
			return
		default:
			var duration time.Duration
			var err error

			key := lg.generateKey(threadID, request_num)
			value := lg.generateValue(lg.valueSize)

			switch lg.workloadType {
			case WorkloadPutAll: {
				// IO load : multiple writes to db
				duration, err = lg.sendPostRequest(key, value)
			}
			case WorkloadGetAll:
				// IO bound: Multiple reads from db
				// First ensure key exists
				if request_num == 0 {
					lg.sendPostRequest(key, value)
				}
				duration, err = lg.sendGetRequest(key)

			case WorkloadGetPopular:
				// CPU/Memory bound: Cache hits
				// Prepopulate popular keys
				if request_num < lg.popularKeySetSize {
					lg.sendPostRequest(key, value)
					time.Sleep(10 * time.Millisecond) // Brief pause for prepopulation
				}
				duration, err = lg.sendGetRequest(key)

			case WorkloadMixed:
				// Mixed workload
				operation := rnd.Intn(100)
				if operation < 60 {
					// 60% reads
					duration, err = lg.sendGetRequest(key)
				} else if operation < 85 {
					// 25% writes
					duration, err = lg.sendPostRequest(key, value)
				} else {
					// 15% deletes
					duration, err = lg.sendDeleteRequest(key)
				}
			}

			lg.recordMetrics(duration, err == nil)

			if err != nil {
				log.Printf("Thread %d: Error at request %d: %v", threadID, request_num, err)
			}

			request_num++
		}
	}
}

func (lg *LoadGenerator) Start() {
	log.Printf("Starting load Testing...")
	log.Printf("Server URL: %s", lg.serverURL)
	log.Printf("Threads: %d", lg.numThreads)
	log.Printf("Duration: %d seconds", lg.durationSeconds)
	log.Printf("Workload: %s", lg.workloadType)
	log.Printf("Value Size: %d bytes", lg.valueSize)
	if lg.workloadType == WorkloadGetPopular {
		log.Printf("Popular Key Set Size: %d", lg.popularKeySetSize)
	}

	startTime := time.Now()

	for i := 0; i < lg.numThreads; i++ {
		lg.wg.Add(1)
		go lg.workerThread(i)
	}

	time.Sleep(time.Duration(lg.durationSeconds) * time.Second)

	/*
TODO: Way to stop threds
*/
	close(lg.stopChan)
	lg.wg.Wait()

	actualDuration := time.Since(startTime).Seconds()
	lg.printResults(actualDuration)
}

// printResults displays performance metrics
func (lg *LoadGenerator) printResults(duration float64) {
	successfulReqs := atomic.LoadUint64(&lg.metrics.successfulRequests)
	failedReqs := atomic.LoadUint64(&lg.metrics.failedRequests)
	totalResponseTime := atomic.LoadUint64(&lg.metrics.totalResponseTime)

	throughput := float64(successfulReqs) / duration
	avgResponseTime := float64(0)
	if successfulReqs > 0 {
		avgResponseTime = float64(totalResponseTime) / float64(successfulReqs)
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("LOAD TEST RESULTS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Workload Type:           %s\n", lg.workloadType)
	fmt.Printf("Number of Threads:       %d\n", lg.numThreads)
	fmt.Printf("Test Duration:           %.2f seconds\n", duration)
	fmt.Printf("Value Size:              %d bytes\n", lg.valueSize)
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Successful Requests:     %d\n", successfulReqs)
	fmt.Printf("Failed Requests:         %d\n", failedReqs)
	fmt.Printf("Total Requests:          %d\n", successfulReqs+failedReqs)
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Average Throughput:      %.2f requests/second\n", throughput)
	fmt.Printf("Average Response Time:   %.2f ms\n", avgResponseTime)

	// Calculate percentiles
	lg.metrics.mutex.Lock()
	if len(lg.metrics.responseTimes) > 0 {
		sortedTimes := make([]time.Duration, len(lg.metrics.responseTimes))
		copy(sortedTimes, lg.metrics.responseTimes)
		sort.Slice(sortedTimes, func(i, j int) bool {
			return sortedTimes[i] < sortedTimes[j]
		})

		p50 := sortedTimes[len(sortedTimes)*50/100].Milliseconds()
		p95 := sortedTimes[len(sortedTimes)*95/100].Milliseconds()
		p99 := sortedTimes[len(sortedTimes)*99/100].Milliseconds()

		fmt.Printf("P50 Response Time:       %d ms\n", p50)
		fmt.Printf("P95 Response Time:       %d ms\n", p95)
		fmt.Printf("P99 Response Time:       %d ms\n", p99)
	}
	lg.metrics.mutex.Unlock()

	fmt.Println(strings.Repeat("=", 60))
}

func main() {
	// Command line flags
	serverURL := flag.String("url", "http://localhost:8080", "Server URL")
	numThreads := flag.Int("threads", 10, "Number of concurrent client threads")
	duration := flag.Int("duration", 60, "Test duration in seconds (default: 300 = 5 minutes)")
	workload := flag.String("workload", "get-popular", "Workload type: put-all, get-all, get-popular, mixed")
	popularKeys := flag.Int("popular-keys", 100, "Number of popular keys for get-popular workload")
	valueSize := flag.Int("value-size", 1024, "Size of values in bytes")

	flag.Parse()

	fmt.Println("KV Store Load Tester")
	fmt.Println("---------------------")
	fmt.Printf("Server URL: %s\n", *serverURL)
	fmt.Printf("Threads: %d\n", *numThreads)
	fmt.Printf("Duration: %d seconds\n", *duration)
	fmt.Printf("Workload: %s\n", *workload)
	fmt.Printf("Popular Keys: %d\n", *popularKeys)
	fmt.Printf("Value Size: %d bytes\n", *valueSize)
	fmt.Println("---------------------")


	validWorkloads := map[string]WorkloadType{
		"put-all":     WorkloadPutAll,
		"get-all":     WorkloadGetAll,
		"get-popular": WorkloadGetPopular,
		"mixed":       WorkloadMixed,
	}

	workloadType, ok := validWorkloads[*workload]
	if !ok {
		log.Fatalf("Invalid workload type: %s. Valid options: put-all, get-all, get-popular, mixed", *workload)
	}

	lg := NewLoadGenerator(*serverURL, *numThreads, *duration, workloadType, *popularKeys, *valueSize)
	lg.Start()
}


func init() {
	rand.Seed(time.Now().UnixNano())
}
