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

	// log.Printf("server.go : Searching for key: %s in cache", key)

	found, value := Cache_Get(key)
	// log.Printf("server.go : Cache lookup for key: %s, value: %s\n", key, value)
	source := "cache"

	if !found {
		// log.Printf("server.go : Searching for key: %s in db", key)
		var err error
		value, err = DB_get(key)
		if err != nil {
			// TODO: Here there can be multiple error like key not found or db connection error.
			if err == sql.ErrNoRows {
				// log.Printf("server.go : Key: %s not found in database.", key)
			}

			http.Error(w, "Key not found", 404)
			// http.Error(w, "Key not found", 200) // Returning 200 for load testing purposes
			return
		}
		source = "database"
		// log.Printf("server.go : Key: %s not found in cache. Retrieved from database.", key)
		Cache_Insert(key, value)
		// log.Printf("server.go : Key: %s found in %s and inserted into cache.", key, source)
	}

	// cache_size, hits, misses := Cache_Get_Details()
	// log.Printf("server.go : Cache Stats - Size: %d, Hits: %d, Misses: %d", cache_size, hits, misses)

	response := Response_payload{
		Key:    key,
		Value:  value,
		Source: source,
	}

	// log.Printf("server.go : Returning key: %s with value: %s from %s", response.Key, response.Value, response.Source)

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

	// log.Printf("server.go : Storing key: %s with value length: %d in db", payload.Key, len(payload.Value))

	err = DB_insert(payload.Key, payload.Value)
	if err != nil {
		http.Error(w, "Failed to store key-value pair in database", http.StatusInternalServerError)
		return
	}

	// I think we should'nt store the new value in cache. Store it only when it is requested.
	Cache_Insert(payload.Key, payload.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{
		"key": payload.Key,
		// "value":   payload.Value,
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

	// log.Printf("server.go : Deleting key: %s", key)

	deleted, err := DB_delete(key)
	if err != nil {
		http.Error(w, "Failed to delete key-value pair from database", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if deleted == "key not found" {
		// http.Error(w, "Key not found", 404)
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{
			"key":     key,
			"message": "Key not found",
		})
	} else {
		Cache_Delete(key)
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{
			"key":     key,
			"message": "Key-value pair deleted successfully",
		})
	}

}
func Server_Start(port string) {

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
