package loadbalancer

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/mayur/kv_load_tester/internal/common"
	"github.com/mayur/kv_load_tester/internal/consistenthashing"
)

type loadBalancer struct {
	proxy          *httputil.ReverseProxy
	backendServers []string
	hashRing       *consistenthashing.HashRing
	mu             sync.Mutex
}

func (lb *loadBalancer) getTargetServer(req *http.Request) string {
	// Get the key from the request URL
	var key string

	switch req.Method {
	case http.MethodGet:
		key = strings.TrimPrefix(req.URL.Path, "/kv-get/")
		// log.Printf("[loadbalancer/loadbalancer.go]: Extracted key: %s from GET request", key)

	case http.MethodPost:
		/*
			the req.body is a stream and can be read only once. So we need to read it here and then create a new reader for the reverse proxy to read it again.

			We need to read the body into byte array and use this to reconstruct the body
		*/

		// Handle this later
		if req.Body == nil {
			break
		}

		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			log.Printf("[loadbalancer/loadbalancer.go]: Error reading request body: %v", err)
			break
		}

		var payload common.Request_payload
		err = json.Unmarshal(bodyBytes, &payload)
		if err != nil {
			log.Printf("[loadbalancer/loadbalancer.go]: Error unmarshaling request body: %v", err)
			break
		}

		key = payload.Key
		// log.Printf("[loadbalancer/loadbalancer.go]: Extracted key: %s from POST request", key)

		// log.Printf("bodyBytes: %s", string(bodyBytes))
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	case http.MethodDelete:
		key = strings.TrimPrefix(req.URL.Path, "/kv-delete/")
		// log.Printf("[loadbalancer/loadbalancer.go]: Extracted key: %s from DELETE request", key)
	}

	if key != "" {
		return lb.hashRing.GetServerForKey(key)
	}

	return lb.backendServers[0]
}

func (lb *loadBalancer) routeRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("[loadbalancer/loadbalancer.go]: Received request : %s %s", r.Method, r.URL.Path)

	lb.proxy.ServeHTTP(w, r)
}

func Init() {
	envErr := godotenv.Load(".env")
	if envErr != nil {
		log.Fatalf("[loadbalancer/loadbalancer.go]: Error loading .env file: %v", envErr)
	}

	loadBalancerPort := os.Getenv("LOAD_BALANCER_PORT")

	if loadBalancerPort == "" {
		loadBalancerPort = "8080"
		log.Println("[loadbalancer/loadbalancer.go]: Load balancer port not set. Using defailt port 8080")
	}

	// Setup the load balancer with the backend address.
	// So that the load balancer can forward requests to them.
	backendServers := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	}
	hashRing := consistenthashing.CreateHashRing(10)
	for _, backend := range backendServers {
		hashRing.AddServerToRing(backend)
	}

	lb := &loadBalancer{
		backendServers: backendServers,
		hashRing:       hashRing,
	}

	// Using round robin algo for load balancing.
	// A reverse proxy which will call the getNextBackend function

	// Direction function gets called on each incoming request modifies each incoming requests to direct it to the selected backend server.
	// Without this, the reverse proxy will not know where to forward the requests.

	// reverseProxy has pool of TCP connections to my backend servers

	lb.proxy = &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			targetBackend := lb.getTargetServer(req)
			log.Printf("[loadbalancer/loadbalancer.go]: Forwarding request to backend: %s", targetBackend)

			// the lb cant just say forward the request to the backend, we have to change the request object so it looks like it was request for the backend server. This is what the Director function does.

			targetBackendURL, _ := url.Parse(targetBackend)
			log.Printf("[loadbalancer/loadbalancer.go]: Parsed target backend URL: %s", targetBackendURL.String())

			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("X-Real-IP", req.RemoteAddr)

			req.URL.Scheme = targetBackendURL.Scheme
			req.URL.Host = targetBackendURL.Host
			req.Host = targetBackendURL.Host
		},
	}

	http.HandleFunc("/", lb.routeRequest)

	log.Println("[loadbalancer/loadbalancer.go]: Starting load balancer on port " + loadBalancerPort)

	startServerErr := http.ListenAndServe(":"+loadBalancerPort, nil)
	if startServerErr != nil {
		log.Fatalf("[loadbalancer/loadbalancer.go]: Failed to start load balancer: %v", startServerErr)
	}
}
