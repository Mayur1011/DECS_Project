package main

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"github.com/mayur/kv_load_tester/internal/cache"
	"github.com/mayur/kv_load_tester/internal/server"
)

func main() {
	env_err := godotenv.Load(".env")
	if env_err != nil {
		log.Fatalf("Error loading .env file: %v", env_err)
	}

	local_cache_size, _ := strconv.Atoi(os.Getenv("CACHE_SIZE"))
	cache.Cache_Create(local_cache_size)
	log.Printf("Cache of size %d created", local_cache_size)

	server.Init()
}
