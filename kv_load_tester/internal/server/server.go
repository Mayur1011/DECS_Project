package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/joho/godotenv"

	"github.com/mayur/kv_load_tester/internal/cache"
	"github.com/mayur/kv_load_tester/internal/common"
	"github.com/mayur/kv_load_tester/internal/database"
	"github.com/mayur/kv_load_tester/internal/loadbalancer"
)

var requestCount uint64 = 0

func getHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&requestCount, 1)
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

	found, value := cache.CacheGet(key)
	source := "cache"

	if !found {
		var err error
		value, err = database.DB_get(key)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "Key not found", http.StatusNotFound)
				return
			}
			// log.Printf("database error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}


		// if err != nil {
		// 	// TODO: Here there can be multiple error like key not found or db connection error.
		// 	// if err == sql.ErrNoRows {
		// 	// log.Printf("server.go : Key: %s not found in database.", key)
		// 	// }
		// 	http.Error(w, "Key not found", 404)
		// 	return
		// }
		source = "database"
		cache.CacheInsert(key, value)
	}

	response := common.Response_payload{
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

func postHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&requestCount, 1)
	if r.Method != "POST" {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	if r.Header.Get("Content-Type") != "" && !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	defer r.Body.Close()
	var payload common.Request_payload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if payload.Key == "" {
		http.Error(w, "Key cannot be empty", http.StatusBadRequest)
		return
	}
	if payload.Value == "" {
		http.Error(w, "Value cannot be empty", http.StatusBadRequest)
		return
	}
	err = database.DB_insert(payload.Key, payload.Value)
	if err != nil {
		http.Error(w, "Failed to store key-value pair in database", http.StatusInternalServerError)
		return
	}
	cache.CacheInsert(payload.Key, payload.Value)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{
		"key":     payload.Key,
		"message": "Key-value pair created successfully",
	})
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&requestCount, 1)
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
		cache.CacheDelete(key)
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{
			"key":     key,
			"message": "Key-value pair deleted successfully",
		})
	}
}

func startServer(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/kv-get/", getHandler)
	mux.HandleFunc("/kv-post", postHandler)
	mux.HandleFunc("/kv-delete/", deleteHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "OK",
		})
	})

	log.Printf("server/server.go : Starting server on port %s", port)
	if httpErr := http.ListenAndServe(":"+port, mux); httpErr != nil {
		log.Fatalf("[server/server.go] : Failed to start server on port %s: %v", port, httpErr)
	}
}

func Init() {
	envErr := godotenv.Load(".env")
	if envErr != nil {
		log.Fatalf("Error loading .env file: %v", envErr)
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8081"
		log.Printf("SERVER_PORT not set in .env file, defaulting to %s", serverPort)
	}

	var registerReq loadbalancer.RegisterServerRequest
	registerReq.ServerAddr = "http://localhost:" + serverPort
	registerReqBytes, err := json.Marshal(registerReq)
	if err != nil {
		log.Fatalf("Error marshaling register request: %v", err)
	}
	// _, err = http.Post(common.ServerURL+"/register-server", "application/json", strings.NewReader(string(registerReqBytes)))
	_, err = http.Post(common.ServerURL+"/register-server", "application/json", bytes.NewReader(registerReqBytes))

	log.Println("Available endpoints:")
	log.Println("  POST   /kv-post        - Create key-value pair")
	log.Println("  GET    /kv-get/{key}    - Read key-value pair")
	log.Println("  DELETE /kv-delete/{key} - Delete key-value pair")
	startServer(serverPort)
}
