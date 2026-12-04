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
	"time"

	"github.com/joho/godotenv"
	"github.com/mayur/kv_load_tester/internal/common"
	"github.com/mayur/kv_load_tester/internal/consistenthashing"
)

var Sp *ServerPool
var Lb *loadBalancer

type RegisterServerRequest struct {
	ServerAddr string `json:"server_addr"`
}

type ServerHealthCheckInfo struct {
	failures        map[string]int
	removeThreshold int
}

type loadBalancer struct {
	proxy    *httputil.ReverseProxy
	hashRing *consistenthashing.HashRing
}

func registerServerHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	Sp.AddServer(req.ServerAddr)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Server registered successfully"))
}

func (lb *loadBalancer) AddServerToRingHelper(serverAddr string) {
	lb.hashRing.AddServerToRing(serverAddr)
}

func (sh *ServerHealthCheckInfo) startHealthCheck() {
	timer := time.NewTicker(5 * time.Second)
	client := http.Client{Timeout: 2 * time.Second}

	// This go routine will run indefinitely
	go func() {
		for range timer.C {
			servers := Sp.GetServers()
			// for _, server := range servers {
			// 	log.Printf("[loadbalancer/loadbalancer.go]: Checking health for server %s\n", server)
			// }
			for _, server := range servers {
				resp, err := client.Get(server + "/health")
				if err != nil {
					// log.Printf("[loadbalancer/loadbalancer.go]: Error occurred while checking health for server %s: %v\n", server, err)
					sh.failures[server]++
					if sh.failures[server] >= sh.removeThreshold {
						// log.Printf("[loadbalancer/loadbalancer.go]: Removing server %s from pool after %d consecutive failures.\n", server, sh.failures[server])
						Sp.RemoveServer(server)
						delete(sh.failures, server)
					}
					continue
				}
				resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					// log.Printf("[loadbalancer/loadbalancer.go]: Health check failed for server %s. Status code: %d\n", server, resp.StatusCode)

					sh.failures[server]++
					if sh.failures[server] >= sh.removeThreshold {
						// log.Printf("[loadbalancer/loadbalancer.go]: Removing server %s from pool after %d consecutive failures.\n", server, sh.failures[server])
						Sp.RemoveServer(server)
						delete(sh.failures, server)
					}
				} else {
					// need to reset failure count if server health check was successfull
					delete(sh.failures, server)
				}
			}
		}
	}()
}

func (lb *loadBalancer) RemoveServerFromRingHelper(serverAddr string) {
	lb.hashRing.RemoveServerFromRing(serverAddr)
}

func (lb *loadBalancer) getTargetServer(req *http.Request) string {
	var key string

	switch req.Method {

	case http.MethodGet:
		{
			key = strings.TrimPrefix(req.URL.Path, "/kv-get/")
			// log.Printf("[loadbalancer/loadbalancer.go]: Extracted key: %s from GET request", key)
		}

	case http.MethodPost:
		{
			/*
				the req.body is a stream and can be read only once. So we need to read it here and then create a new reader for the reverse proxy to read it again.
				We need to read the body into byte array and use this to reconstruct the body
			*/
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
		}

	case http.MethodDelete:
		{
			key = strings.TrimPrefix(req.URL.Path, "/kv-delete/")
			// log.Printf("[loadbalancer/loadbalancer.go]: Extracted key: %s from DELETE request", key)
		}

	}

	if key != "" {
		return lb.hashRing.GetServerForKey(key)
	}

	return ""
}

func (lb *loadBalancer) routeRequest(w http.ResponseWriter, r *http.Request) {
	targetServer := lb.getTargetServer(r)
	if targetServer == "" {
		http.Error(w, "No backend server available to handle the request", http.StatusServiceUnavailable)
		return
	}

	// log.Printf("[loadbalancer/loadbalancer.go]: Routing request for key to backend server: %s\n", targetServer)

	r.Header.Set("X-Target-Server", targetServer)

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

	Sp = NewServerPool(10)

	log.Printf("[loadbalancer/loadbalancer.go]: Initialized server pool with max servers: %d\n", Sp.maxServers)

	Lb = &loadBalancer{
		hashRing: consistenthashing.CreateHashRing(10),
	}

	sh := &ServerHealthCheckInfo{
		failures:        make(map[string]int),
		removeThreshold: 3,
	}
	sh.startHealthCheck()

	// We need a callback function so whenever a server calls AddServer function, the call back should update the hash ring present in the load balancer.
	Sp.setAddServerCallback(func(serverAddr string) {
		// Lb.AddServerToRingHelper(serverAddr)
		Lb.hashRing.AddServerToRing(serverAddr)
	})

	Sp.setRemoveServerCallback(func(serverAddr string) {
		Lb.hashRing.RemoveServerFromRing(serverAddr)
	})

	// Direction function gets called on each incoming request modifies each incoming requests to direct it to the selected backend server.
	// Without this, the reverse proxy will not know where to forward the requests.

	// reverseProxy has pool of TCP connections to my backend servers

	Lb.proxy = &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			targetBackend := req.Header.Get("X-Target-Server")

			if targetBackend == "" {
				log.Printf("[loadbalancer/loadbalancer.go]: No backend servers available to handle the request.")
				return
			}

			// the lb cant just say forward the request to the backend, we have to change the request object so it looks like it was request for the backend server. This is what the Director function does.

			targetBackendURL, err := url.Parse(targetBackend)
			if err != nil {
				log.Printf("invalid backend url: %v", err)
				return
			}
			// log.Printf("[loadbalancer/loadbalancer.go]: Parsed target backend URL: %s", targetBackendURL.String())

			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("X-Real-IP", req.RemoteAddr)

			req.URL.Scheme = targetBackendURL.Scheme
			req.URL.Host = targetBackendURL.Host
			req.Host = targetBackendURL.Host
		},
	}

	http.HandleFunc("/register-server", registerServerHandler)
	http.HandleFunc("/", Lb.routeRequest)

	log.Println("[loadbalancer/loadbalancer.go]: Starting load balancer on port " + loadBalancerPort)

	startServerErr := http.ListenAndServe(":"+loadBalancerPort, nil)
	if startServerErr != nil {
		log.Fatalf("[loadbalancer/loadbalancer.go]: Failed to start load balancer: %v", startServerErr)
	}
}
