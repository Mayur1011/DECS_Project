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

func (lb* loadBalancer) routeRequest(w http.ResponseWriter, r *http.Request) {
	// log.Printf("loadbalancer/loadbalancer.go: Received request : %s %s", r.Method, r.URL.Path)
	lb.proxy.ServeHTTP(w, r)
	// log.Printf("loadbalancer/loadbalancer.go: Forwarded request to backend server")
}

func Init(){
	envErr := godotenv.Load(".env")
	if envErr != nil {
		log.Fatalf("loadbalancer/loadbalancer.go: Error loading .env file: %v", envErr)
	}

	loadBalancerPort := os.Getenv("LOAD_BALANCER_PORT")

	if loadBalancerPort == "" {
		loadBalancerPort = "8080"
		log.Println("loadbalancer/loadbalancer.go: Load balancer port not set. Using defailt port 8080")
	}

	backendServer1 := os.Getenv("BACKEND_SERVER1_PORT")
	backendServer2 := os.Getenv("BACKEND_SERVER2_PORT")
	backendServer3 := os.Getenv("BACKEND_SERVER3_PORT")

	if backendServer1 == "" {
		backendServer1 = "8081"
		log.Println("loadbalancer/loadbalancer.go: Backend server 1 port not set. Using default part 8081")
	}
	if backendServer2 == "" {
		backendServer2 = "8082"
		log.Println("loadbalancer/loadbalancer.go: server 2 port not set. Using default port 8082")
	}
	if backendServer3 == "" {
		backendServer3 = "8083"
		log.Println("loadbalancer/loadbalancer.go: server 3 port not set. Using default port 8083")
	}

	// Setup the load balancer with the backend address.
	// So that the load balancer can forward requests to them.
	backendServers := []string {
		"http://localhost:" + backendServer1,
		"http://localhost:" + backendServer2,
		"http://localhost:" + backendServer3,
	}

	lb := &loadBalancer {
		backendServers: backendServers,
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

	http.HandleFunc("/", lb.routeRequest);

	startServerErr := http.ListenAndServe(":" + loadBalancerPort, nil)
	if startServerErr != nil {
		log.Fatalf("loadbalancer/loadbalancer.go: Failed to start load balancer: %v", startServerErr)
	}
}
