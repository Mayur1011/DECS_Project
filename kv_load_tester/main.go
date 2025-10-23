package main

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	// "gorm.io/driver/postgres"
	// "gorm.io/gorm"
)

func main() {
	env_err := godotenv.Load(".env")
	if env_err != nil {
		log.Fatalf("Error loading .env file: %v", env_err)
	}
	host := os.Getenv("POSTGRES_HOST")
	port, port_err := strconv.Atoi(os.Getenv("POSTGRES_PORT"))
	if port_err != nil {
		log.Fatalf("Invalid port number: %v", port_err)
	}
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	// var db_connect_err error
	db, db_connect_err := DB_connect(host, port, user, password, dbname)
	if db_connect_err != nil {
		log.Fatalf("Failed to connect to database: %v", db_connect_err)
	} else {
		log.Println("Successfully connected to the database")
	}
	defer db.Close()

	create_table_err := DB_create_table(db)
	if create_table_err != nil {
		log.Fatalf("Failed to create table: %v", create_table_err)
	} else {
		log.Println("Table created or already exists")
	}

	local_cache_size, _ := strconv.Atoi(os.Getenv("CACHE_SIZE"))
	local_cache := Cache_Create(local_cache_size)
	log.Printf("Cache of size %d created", local_cache.max_size)

	Server_Start(os.Getenv("SERVER_PORT"), local_cache, db)
}
