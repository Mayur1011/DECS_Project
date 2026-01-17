package server

import (
	"os"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"github.com/joho/godotenv"


	"github.com/mayur/kv_load_tester/cache"
	"github.com/mayur/kv_load_tester/database"
)

type Request_payload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Response_payload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

var request_count uint64 = 0

func handle_Get(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&request_count, 1)
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	key := strings.TrimPrefix(r.URL.Path, "/kv-get/")
	// triming is not good approach.
	if key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	found, value := cache.Cache_Get(key)
	source := "cache"

	if !found {
		var err error
		value, err = database.DB_get(key)
		if err != nil {
			// TODO: Here there can be multiple error like key not found or db connection error.
			// if err == sql.ErrNoRows {
				// log.Printf("server.go : Key: %s not found in database.", key)
			// }
			http.Error(w, "Key not found", 404)
			return
		}
		source = "database"
		cache.Cache_Insert(key, value)
	}

	response := Response_payload{
		Key:    key,
		Value:  value,
		Source: source,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(response)
	// json.NewEncoder(w).Encode(map[string]string{
	// 	"key":    key,
	// 	"value":  value,
	// 	"source": source,
	// })
}

func handle_Post(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&request_count, 1)
	if r.Method != "POST" {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "" && !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	defer r.Body.Close()

	var payload Request_payload
	err := json.NewDecoder(r.Body).Decode(&payload)

	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if payload.Key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	err = database.DB_insert(payload.Key, payload.Value)
	if err != nil {
		http.Error(w, "Failed to store key-value pair in database", http.StatusInternalServerError)
		return
	}

	cache.Cache_Insert(payload.Key, payload.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{
		"key": payload.Key,
		"message": "Key-value pair created successfully",
	})
}

func handle_Delete(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&request_count, 1)
	if r.Method != http.MethodDelete {
		http.Error(w, "Invalid request method", 405)
		return
	}

	key := strings.TrimPrefix(r.URL.Path, "/kv-delete/")
	if key == "" {
		http.Error(w, "Key cannot be empty", 400)
		return
	}

	deleted, err := database.DB_delete(key)
	if err != nil {
		http.Error(w, "Failed to delete key-value pair from database", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if deleted == "key not found" {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{
			"key":     key,
			"message": "Key not found",
		})
	} else {
		cache.Cache_Delete(key)
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{
			"key":     key,
			"message": "Key-value pair deleted successfully",
		})
	}
}

func startServer(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/kv-get/", handle_Get)
	mux.HandleFunc("/kv-post", handle_Post)
	mux.HandleFunc("/kv-delete/", handle_Delete)

	log.Printf("server/server.go : Starting server on port %s", port)
	httpErr := http.ListenAndServe(":"+port, mux)
	if httpErr != nil {
		log.Fatalf("server/server.go : Failed to start server on port %s: %v", port, httpErr)
	}
}

func Init() {
	envErr := godotenv.Load(".env")
	if envErr != nil {
		log.Fatalf("Error loading .env file: %v", envErr)
	}

	server1Port := os.Getenv("BACKEND_SERVER1_PORT")
	server2Port := os.Getenv("BACKEND_SERVER2_PORT")
	server3Port := os.Getenv("BACKEND_SERVER3_PORT")

	if server1Port == "" {
		server1Port = "8081"
		log.Printf("server/server.go : BACKEND_SERVER1_PORT not set. Using default port %s", server1Port)
	}

	if server2Port == "" {
		server2Port = "8082"
		log.Printf("server/server.go : BACKEND_SERVER2_PORT not set. Using default port %s", server2Port)
	}

	if server3Port == "" {
		server3Port = "8083"
		log.Printf("server/server.go : BACKEND_SERVER3_PORT not set. Using default port %s", server3Port)
	}

	log.Println("Available endpoints:")
	log.Println("  POST   /kv-post/        - Create key-value pair")
	log.Println("  GET    /kv-get/{key}    - Read key-value pair")
	log.Println("  DELETE /kv-delete/{key} - Delete key-value pair")

	go startServer(server1Port)
	go startServer(server2Port)
	go startServer(server3Port)
	
	select {}
}
