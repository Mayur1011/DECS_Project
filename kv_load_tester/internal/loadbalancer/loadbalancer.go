package loadbalancer

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type loadBalancer struct {
	proxy                *httputil.ReverseProxy
	backendServers       []string
	current_server_index int
	mu                   sync.Mutex
}

func (lb *loadBalancer) getNextBackend() string {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	backend := lb.backendServers[lb.current_server_index]
	lb.current_server_index = (lb.current_server_index + 1) % len(lb.backendServers)
	return backend
}

func (lb *loadBalancer) routeRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("[loadbalancer/loadbalancer.go]: Received request : %s %s", r.Method, r.URL.Path)
	log.Printf("[loadbalancer/loadbalancer.go]: Forwarding request to backend server number %d", lb.current_server_index+1)
	lb.proxy.ServeHTTP(w, r)
	// log.Printf("loadbalancer/loadbalancer.go: Forwarded request to backend server")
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

	lb := &loadBalancer{
		backendServers:       backendServers,
		current_server_index: 0,
	}

	// Using round robin algo for load balancing.
	// A reverse proxy which will call the getNextBackend function

	// Direction function modifies each incoming requests
	// to direct it to the selected backend server.
	// Without this, the reverse proxy will not know where to forward the requests.

	lb.proxy = &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			targetBackend := lb.getNextBackend()
			targetBackendURL, _ := url.Parse(targetBackend)

			req.URL.Scheme = targetBackendURL.Scheme
			req.URL.Host = targetBackendURL.Host
			req.Host = targetBackendURL.Host

			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("X-Real-IP", req.RemoteAddr)
		},
	}

	http.HandleFunc("/", lb.routeRequest)

	log.Println("[loadbalancer/loadbalancer.go]: Starting load balancer on port " + loadBalancerPort)

	startServerErr := http.ListenAndServe(":"+loadBalancerPort, nil)
	if startServerErr != nil {
		log.Fatalf("[loadbalancer/loadbalancer.go]: Failed to start load balancer: %v", startServerErr)
	}
}
