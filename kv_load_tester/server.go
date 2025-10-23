package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
)

type Server struct {
	cache        *Cache
	db           *sql.DB
	requestCount uint64
}

type RequestPayload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ResponsePayload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

var server = &Server{nil, nil, 0}

func handle_Get(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&server.requestCount, 1)
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	key := strings.TrimPrefix(r.URL.Path, "/kv-get/")
	if key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	found, value := server.cache.Cache_Get(key)
	source := "cache"
	log.Printf("server.go : Retrieving key: %s", key)

	if !found {
		var err error
		value, err = DB_get(server.db, key)
		if err != nil {
			// http.Error(w, "Key not found", 404)
			http.Error(w, "Key not found", 200) // Returning 200 for load testing purposes
			return
		}
		source = "database"
		log.Printf("server.go : Key: %s not found in cache. Retrieved from database.", key)

		server.cache.Cache_Insert(key, value)
		log.Printf("server.go : Key: %s inserted into cache after database retrieval.", key)
	}

	response := ResponsePayload{
		Key:    key,
		Value:  value,
		Source: source,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(response)
}

func handle_Post(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&server.requestCount, 1)
	if r.Method != "POST" {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "" && !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	defer r.Body.Close()

	var payload RequestPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if payload.Key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	log.Printf("server.go : Storing key: %s with value length: %d", payload.Key, len(payload.Value))

	err = DB_insert(server.db, payload.Key, payload.Value)
	if err != nil {
		http.Error(w, "Failed to store key-value pair in database", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Key-value pair created successfully",
		"key":     payload.Key,
	})
}

func handle_Delete(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&server.requestCount, 1)
	if r.Method != http.MethodDelete {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	key := strings.TrimPrefix(r.URL.Path, "/kv-delete/")
	if key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}

	log.Printf("server.go : Deleting key: %s", key)

	err := DB_delete(server.db, key)
	if err != nil {
		http.Error(w, "Failed to delete key-value pair from database", http.StatusInternalServerError)
		return
	}

	server.cache.Cache_Delete(key)
	log.Printf("server.go : Key: %s deleted from cache", key)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Key-value pair deleted successfully",
		"key":     key,
	})
}

func Server_Start(port string, cache *Cache, db *sql.DB) {
	server.cache = cache
	server.db = db

	http.HandleFunc("/kv-get/", handle_Get)
	http.HandleFunc("/kv-post", handle_Post)
	http.HandleFunc("/kv-delete/", handle_Delete)

	log.Printf("Server starting on port %s", port)
	log.Println("Available endpoints:")
	log.Println("  POST   /kv-post/        - Create key-value pair")
	log.Println("  GET    /kv-get/{key}    - Read key-value pair")
	log.Println("  DELETE /kv-delete/{key} - Delete key-value pair")

	error := http.ListenAndServe(fmt.Sprintf(":%s", port), nil)
	if error != nil {
		log.Fatalf("server.go : Failed to start server: %v", error)
	}

	// TODO: Table clean up after shutdown. I close the server with SIGINT so i need to add truncate logic in to that handler. For now I just truncate at the start of the server when creating the table.
}
