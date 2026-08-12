package main

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/mayur/kv_load_tester/internal/cache"
	"github.com/mayur/kv_load_tester/internal/database"
	"github.com/mayur/kv_load_tester/internal/server"
)

func main() {
	if envErr := godotenv.Load((".env")); envErr != nil {
		log.Fatalf("Error loading .env file: %v", envErr)
	}

	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	// Primary (writer)
	host := os.Getenv("POSTGRES_HOST")
	port, _ := strconv.Atoi(os.Getenv("POSTGRES_PORT"))
	if db_connect_err := database.DB_connect(host, port, user, password, dbname); db_connect_err != nil {
		log.Fatalf("Failed to connect to primary database: %v", db_connect_err)
	} else {
		log.Println("Successfully connected to primary database")
	}

	defer func() {
		if err := database.DBClose(); err != nil {
			log.Printf("Error closing database connections: %v", err)
		}
	}()

	cacheSize, _ := strconv.Atoi(os.Getenv("CACHE_SIZE"))
	cache.Init(cacheSize)
	log.Printf("Cache initialized with size: %d", cacheSize)

	server.Init()
}
