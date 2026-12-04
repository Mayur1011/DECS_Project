package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/joho/godotenv"
)

type request_payload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type response_payload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

type Metrics struct {
	successfull_requests uint64
	failed_requests      uint64
	total_response_time  uint64 // in ms
	mutex                sync.Mutex
	response_time_arr    []time.Duration
}

type WorkloadType string

const (
	WorkloadPutAll     WorkloadType = "put-all"
	WorkloadGetPopular WorkloadType = "get-popular"
)

type LoadGenerator struct {
	serverURL          string
	num_threads        int
	duration_seconds   int
	workload_type      WorkloadType
	metrics            *Metrics
	httpClient         *http.Client
	stop_routines      chan struct{}
	wg                 sync.WaitGroup
	no_of_popular_keys int
	value_size         int
}

func NewLoadGenerator(serverURL string, num_threads int, duration int, workload WorkloadType, popularKeys int, value_size int) *LoadGenerator {
	return &LoadGenerator{
		serverURL:          serverURL,
		num_threads:        num_threads,
		duration_seconds:   duration,
		workload_type:      workload,
		metrics:            &Metrics{},
		httpClient:         &http.Client{},
		stop_routines:      make(chan struct{}),
		no_of_popular_keys: popularKeys,
		value_size:         value_size,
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

func (lg *LoadGenerator) post_request(key, value string) (time.Duration, error) {
	payload := request_payload{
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

	/*
		If i dont read all the respoonse body there is still unread data left in the TCP stream. So there is some data means Go's HTTP client cannot reuse that connection because the stream is "dirty" or incomplete.
		TODO: Why ? Doesnt go override the previous response body when new request is made on same connection ?
	*/
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != 201 {
		return duration, fmt.Errorf("POST failed with status: %d", resp.StatusCode)
	}

	return duration, nil
}

func (lg *LoadGenerator) get_request(key string) (time.Duration, error) {
	startTime := time.Now()
	resp, err := lg.httpClient.Get(fmt.Sprintf("%s/kv-get/%s", lg.serverURL, key))
	duration := time.Since(startTime)

	if err != nil {
		return duration, err
	}
	defer resp.Body.Close()

	io.Copy(io.Discard, resp.Body)

	// bodyBytes, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	return duration, fmt.Errorf("reading body failed: %v", err)
	// }
	if resp.StatusCode != 200 {
		return duration, fmt.Errorf("GET failed with status: %d", resp.StatusCode)
	} else {
		// var response response_payload
		// log.Printf("loadtest.go : resp.Body: %v", resp.Body)
		// if err := json.Unmarshal(bodyBytes, &response); err != nil {
		// 	return duration, fmt.Errorf("GET response decode failed: %v", err)
		// }
		// log.Printf("loadtest.go : GET body: %s", string(bodyBytes))
		// err := json.NewDecoder(resp.Body).Decode(&response)
		// if err != nil {
		// 	return duration, fmt.Errorf("GET response decode failed: %v", err)
		// }
		// log.Printf("loadtest.go : GET Response: Key=%s, Value=%s, Source=%s", response.Key, response.Value, response.Source)
	}

	return duration, nil
}

func (lg *LoadGenerator) update_metrics(duration time.Duration, request_status bool) {
	// Update metrics based on request status
	if request_status {
		atomic.AddUint64(&lg.metrics.successfull_requests, 1)
		atomic.AddUint64(&lg.metrics.total_response_time, uint64(duration.Microseconds()))
		lg.metrics.mutex.Lock()
		lg.metrics.response_time_arr = append(lg.metrics.response_time_arr, duration)
		lg.metrics.mutex.Unlock()
	} else {
		atomic.AddUint64(&lg.metrics.failed_requests, 1)
	}
}

func (lg *LoadGenerator) handle_client(threadID int) {
	defer lg.wg.Done()

	request_num := 0
	value := lg.generateValue(lg.value_size)

	for {
		select {
		case <-lg.stop_routines:
			return
		default:
			var duration time.Duration
			var err error

			switch lg.workload_type {
			case WorkloadPutAll:
				// IO load : Inserting multiple key-value pairs into db
				// key := lg.generateKey(threadID, request_num)
				key := fmt.Sprintf("%d_%d", threadID, request_num)
				duration, err = lg.post_request(key, value)
				if err != nil {
					log.Printf("Thread %d: Error posting key %s: %v", threadID, key, err)
				}
			case WorkloadGetPopular:
				// CPU/Memory bound: Cache hits
				// First I need to fill the cache with popular keys (Dont forget to check the cache size in server)
				// Now before starting to send get requests, i need to fill the cache
				// In my current implementation.  I will pre-fill the popular keys before starting the load test
				key := strconv.Itoa(rand.Intn(lg.no_of_popular_keys))
				duration, err = lg.get_request(key)
				if err != nil {
					log.Printf("Thread %d: Error getting popular key %s: %v", threadID, key, err)
				}
			}

			lg.update_metrics(duration, err == nil)

			if err != nil {
				log.Printf("Thread %d: Error at request %d: %v", threadID, request_num, err)
			}

			request_num++
		}
	}
}

func (lg *LoadGenerator) Start() {
	rand.Seed(time.Now().UnixNano())
	err := godotenv.Load("../.env")
	if err != nil {
		log.Printf("Error leading .env file: %v", err)
	}
	log.Printf("Starting load Testing...")
	log.Printf("Server URL: %s", lg.serverURL)
	log.Printf("Threads: %d", lg.num_threads)
	log.Printf("Duration: %d seconds", lg.duration_seconds)
	log.Printf("Workload: %s", lg.workload_type)
	log.Printf("Value Size: %d bytes", lg.value_size)
	if lg.workload_type == WorkloadGetPopular {
		if lg.no_of_popular_keys == 0 {
			lg.no_of_popular_keys, _ = strconv.Atoi(os.Getenv("CACHE_SIZE"))
		}
		log.Printf("No of Popular Keys: %d", lg.no_of_popular_keys)
		// log.Printf("Pre-filling popular keys...")
		for i := 0; i < lg.no_of_popular_keys; i++ {
			key := strconv.Itoa(i)
			// key := strconv.Itoa(rand.Intn(lg.no_of_popular_keys + 1))
			value := lg.generateValue(lg.value_size)
			lg.post_request(key, value)
		}
		// log.Printf("Pre-filling of popular keys completed.")
		time.Sleep(1 * time.Second)
		// log.Printf("Starting load test after pre-filling popular keys...")
	}

	startTime := time.Now()

	for i := 0; i < lg.num_threads; i++ {
		lg.wg.Add(1)
		go lg.handle_client(i) // goroutine - nice concept
	}

	time.Sleep(time.Duration(lg.duration_seconds) * time.Second)

	/* TODO: Way to stop threads */
	close(lg.stop_routines)
	lg.wg.Wait()

	actual_duration := time.Since(startTime).Seconds()
	lg.print_results(actual_duration)
}

func (lg *LoadGenerator) print_results(duration float64) {
	successful_reqs := atomic.LoadUint64(&lg.metrics.successfull_requests)
	failed_reqs := atomic.LoadUint64(&lg.metrics.failed_requests)
	total_response_time := atomic.LoadUint64(&lg.metrics.total_response_time)

	average_throughput := float64(successful_reqs) / duration
	average_response_time := float64(0)
	if successful_reqs > 0 {
		average_response_time = float64(total_response_time) / float64(successful_reqs)
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("LOAD TEST RESULTS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Workload Type:           %s\n", lg.workload_type)
	fmt.Printf("Number of Threads:       %d\n", lg.num_threads)
	fmt.Printf("Test Duration:           %.2f seconds\n", duration)
	fmt.Printf("Value Size:              %d bytes\n", lg.value_size)
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Successful Requests:     %d\n", successful_reqs)
	fmt.Printf("Failed Requests:         %d\n", failed_reqs)
	fmt.Printf("Total Requests:          %d\n", successful_reqs+failed_reqs)
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Average Throughput:      %.2f requests/second\n", average_throughput)
	fmt.Printf("Average Response Time:   %.2f ms\n", average_response_time)

	fmt.Println(strings.Repeat("=", 60))

	switch lg.workload_type {
	case WorkloadPutAll:
		file, err := os.OpenFile("put_all.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("Error opening put_all.txt: %v", err)
			return
		}
		defer file.Close()

		entry := fmt.Sprintf("%d,%d,%.2f,%.2f\n", lg.num_threads, lg.duration_seconds, average_throughput, average_response_time)
		if _, err := file.WriteString(entry); err != nil {
			log.Printf("Error writing to put_all.txt: %v", err)
		}
	case WorkloadGetPopular:
		file, err := os.OpenFile("popular_keys.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("Error opening popular_keys.txt: %v", err)
			return
		}
		defer file.Close()

		entry := fmt.Sprintf("%d,%d,%d,%.2f,%.2f\n", lg.num_threads, lg.duration_seconds, lg.no_of_popular_keys, average_throughput, average_response_time)
		if _, err := file.WriteString(entry); err != nil {
			log.Printf("Error writing to popular_keys.txt: %v", err)
		}
	}

	arr := lg.metrics.response_time_arr
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] < arr[j]
	})
	// log.Printf("Sorted response time array: %v", arr)
	pct := func(p float64) time.Duration {
		if len(arr) == 0 { return 0 }
		idx := int(p * float64(len(arr)))
		return arr[idx]
	}
	log.Printf("50th percentile: %v", pct(0.50))
	log.Printf("95th percentile: %v", pct(0.95))
	log.Printf("99th percentile: %v", pct(0.99))

}

func main() {
	// Command line flags
	serverURL := flag.String("url", "http://localhost:8080", "Server URL")
	num_threads := flag.Int("threads", 10, "Number of concurrent client threads")
	duration := flag.Int("duration", 60, "Test duration in seconds (default: 300 = 5 minutes)")
	workload := flag.String("workload", "get-popular", "Workload type: put-all, get-popular")
	popularKeys := flag.Int("popular-keys", 0, "Number of popular keys for get-popular workload")
	value_size := flag.Int("value-size", 1024, "Size of values in bytes")

	flag.Parse()

	validWorkloads := map[string]WorkloadType{
		"put-all":     WorkloadPutAll,
		"get-popular": WorkloadGetPopular,
	}

	workload_type, ok := validWorkloads[*workload]
	if !ok {
		log.Fatalf("Invalid workload type: %s. Valid options: put-all, get-popular", *workload)
	}

	lg := NewLoadGenerator(*serverURL, *num_threads, *duration, workload_type, *popularKeys, *value_size)
	lg.Start()
}
