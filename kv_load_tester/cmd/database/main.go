package main

import (
	"log"
	"os"
	"strconv"

	// "gorm.io/driver/postgres"
	// "gorm.io/gorm"
	"github.com/joho/godotenv"
	"github.com/mayur/kv_load_tester/internal/database"
)

func main() {
	if envErr := godotenv.Load((".env")); envErr != nil {
		log.Fatalf("Error loading .env file: %v", envErr)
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
	db_connect_err := database.DB_connect(host, port, user, password, dbname)
	if db_connect_err != nil {
		log.Fatalf("Failed to connect to database: %v", db_connect_err)
	} else {
		log.Println("Successfully connected to the database")
	}

	defer func() {
		if err := database.DBClose(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	create_table_err := database.DB_create_table()
	if create_table_err != nil {
		log.Fatalf("Failed to create table: %v", create_table_err)
	} else {
		log.Println("Table created or already exists")
	}

}
