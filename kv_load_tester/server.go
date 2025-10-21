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

	if !found {
		var err error
		value, err = DB_get(server.db, key)
		if err != nil {
			http.Error(w, "Key not found", http.StatusNotFound)
			return
		}
		source = "database"

		server.cache.Cache_Insert(key, value)
	}

	response := ResponsePayload{
		Key:    key,
		Value:  value,
		Source: source,
	}

	w.Header().Set("Content-Type", "application/json")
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

	log.Printf("Storing key: %s with value length: %d", payload.Key, len(payload.Value))

	err = DB_insert(server.db, payload.Key, payload.Value)
	if err != nil {
		http.Error(w, "Failed to store key-value pair in database", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Key-value pair created successfully",
		"key":     payload.Key,
	})
}
func Server_Start(port string, cache *Cache, db *sql.DB) {
	server.cache = cache
	server.db = db

	http.HandleFunc("/kv-get/", handle_Get)
	http.HandleFunc("/kv-post", handle_Post)

	log.Printf("Server starting on port %s", port)
	log.Println("Available endpoints:")
	log.Println("  POST   /kv-post/       - Create key-value pair")
	log.Println("  GET    /kv-get/{key}   - Read key-value pair")

	error := http.ListenAndServe(fmt.Sprintf(":%s", port), nil)
	if error != nil {
		log.Fatalf("Failed to start server: %v", error)
	}
}
