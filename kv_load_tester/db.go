package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	// _ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func DB_connect(host string, port int, user string, password string, dbname string) error {
	psql_info := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	var err error
	db, err = sql.Open("postgres", psql_info)
	if err != nil {
		return fmt.Errorf("error opening database: %v", err)
	}
	err = db.Ping()
	if err != nil {
		return fmt.Errorf("error connecting to the database: %v", err)
	}
	return nil
}

func DB_create_table() error {
	create_table_query := `
	CREATE TABLE IF NOT EXISTS kvstore (
	key VARCHAR(256) PRIMARY KEY,
	value TEXT NOT NULL
	);`
	_, err := db.Exec(create_table_query)
	if err != nil {
		return fmt.Errorf("error creating table: %v", err)
	}
	// log.Println("db.go : Table 'kvstore' created or already exists")

	truncate_table_query := `TRUNCATE TABLE kvstore;`
	_, err = db.Exec(truncate_table_query)
	if err != nil {
		return fmt.Errorf("error truncating table: %v", err)
	}
	// log.Println("db.go : Table 'kvstore' truncated")
	return nil
}

func DB_insert(key string, value string) error {
	// log.Printf("db.go : Inserting key: %s with value length: %d", key, len(value))

	insert_query := `
	INSERT INTO kvstore (key, value)
	VALUES ($1, $2)
	ON CONFLICT (key)
	DO UPDATE SET value = EXCLUDED.value;`

	// I need to ensuer that the kv pair is stored in the disk before returning
	_, err := db.Exec(insert_query, key, value)
	if err != nil {
		log.Printf("db.go : Error inserting key-value pair: %v", err)
		return fmt.Errorf("error inserting key-value pair: %v", err)
	}
	return nil
}

// func DB_insert(db *sql.DB, key string, value string) error {
// 	log.Printf("db.go : Inserting key: %s with value length: %d", key, len(value))

// 	_, err := db.Exec("SET LOCAL synchronous_commit = on;")
// 	if err != nil {
// 		return fmt.Errorf("failed to set synchronous_commit: %v", err)
// 	}

// 	_, err = db.Exec("BEGIN;")
// 	if err != nil {
// 		return fmt.Errorf("db.go : Failed to begin transaction: %v", err)
// 	}

// 	insertQuery := `
// 	INSERT INTO kvstore (key, value)
// 	VALUES ($1, $2)
// 	ON CONFLICT (key)
// 	DO UPDATE SET value = EXCLUDED.value;`

// 	_, err = db.Exec(insertQuery, key, value)
// 	if err != nil {
// 		db.Exec("ROLLBACK;")
// 		return fmt.Errorf("error inserting key-value pair: %v", err)
// 	}

// 	_, err = db.Exec("COMMIT;")
// 	if err != nil {
// 		db.Exec("ROLLBACK;")
// 		return fmt.Errorf("commit failed: %v", err)
// 	}

// 	return nil
// }

func DB_get(key string) (string, error) {
	// log.Printf("db.go : Retrieving value for key: %s from db", key)
	get_query := `SELECT value FROM kvstore WHERE key = $1;`

	var value string
	err := db.QueryRow(get_query, key).Scan(&value)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("key not found")
		}
		return "", fmt.Errorf("error retrieving value: %v", err)
	}
	return value, nil
}

// func DB_delete(key string) error {
	// log.Printf("db.go : Deleting key: %s", key)
// 	delete_query := `DELETE FROM kvstore WHERE key = $1;`

// 	_, err := db.Exec(delete_query, key)
// 	if err != nil {
// 		return fmt.Errorf("error deleting key-value pair: %v", err)
// 	}

// 	// Delete from cache
// 	return nil
// }

func DB_delete(key string) (string, error) {
	// log.Printf("db.go : Deleting key: %s", key)
	delete_query := `DELETE FROM kvstore WHERE key = $1;`

	result, err := db.Exec(delete_query, key)
	if err != nil {
		return "", fmt.Errorf("error deleting key-value pair: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("error getting rows affected: %v", err)
	}

	if rowsAffected == 0 {
		// log.Printf("db.go : Key %s not found in database", key)
		return "key not found", nil
	}

	// log.Printf("db.go : Key %s deleted successfully", key)
	return "key deleted", nil
}




// package main
//
// import (
// 	"database/sql"
// 	"fmt"
// 	// "log"
// 	_ "github.com/lib/pq"
// )
//
// var db *sql.DB
//
// func DB_connect(host string, port int, user string, password string, dbname string) error {
// 	psql_info := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
// 		host, port, user, password, dbname)
// 	var err error
// 	db, err = sql.Open("postgres", psql_info)
// 	if err != nil {
// 		return fmt.Errorf("error opening database: %v", err)
// 	}
//
// 	// Minimize connection pooling - force more connection overhead
// 	db.SetMaxOpenConns(1)
// 	db.SetMaxIdleConns(0)
//
// 	err = db.Ping()
// 	if err != nil {
// 		return fmt.Errorf("error connecting to the database: %v", err)
// 	}
//
// 	// Set aggressive settings at session level
// 	queries := []string{
// 		"SET synchronous_commit TO on",
// 		"SET fsync TO on",
// 		"SET work_mem TO '1MB'",
// 		"SET temp_buffers TO '1MB'",
// 	}
//
// 	for _, query := range queries {
// 		_, err = db.Exec(query)
// 		if err != nil {
// 			// log.Printf("Warning setting parameter: %v", err)
// 		}
// 	}
//
// 	return nil
// }
//
// func DB_create_table() error {
// 	create_table_query := `
// 	CREATE TABLE IF NOT EXISTS kvstore (
// 		key VARCHAR(256) PRIMARY KEY,
// 		value TEXT NOT NULL
// 	);`
// 	_, err := db.Exec(create_table_query)
// 	if err != nil {
// 		return fmt.Errorf("error creating table: %v", err)
// 	}
// 	// log.Println("db.go : Table 'kvstore' created or already exists")
//
// 	truncate_table_query := `TRUNCATE TABLE kvstore;`
// 	_, err = db.Exec(truncate_table_query)
// 	if err != nil {
// 		return fmt.Errorf("error truncating table: %v", err)
// 	}
//
// 	// Force checkpoint to flush everything to disk
// 	_, _ = db.Exec("CHECKPOINT")
//
// 	// log.Println("db.go : Table 'kvstore' truncated")
// 	return nil
// }
//
// func DB_insert(key string, value string) error {
// 	// log.Printf("db.go : Inserting key: %s with value length: %d", key, len(value))
//
// 	// Use explicit transaction
// 	tx, err := db.Begin()
// 	if err != nil {
// 		return fmt.Errorf("error beginning transaction: %v", err)
// 	}
// 	defer tx.Rollback()
//
// 	// Force synchronous commit
// 	_, err = tx.Exec("SET LOCAL synchronous_commit TO on")
// 	if err != nil {
// 		return fmt.Errorf("error setting synchronous_commit: %v", err)
// 	}
//
// 	insert_query := `
// 	INSERT INTO kvstore (key, value)
// 	VALUES ($1, $2)
// 	ON CONFLICT (key)
// 	DO UPDATE SET value = EXCLUDED.value;`
//
// 	_, err = tx.Exec(insert_query, key, value)
// 	if err != nil {
// 		// log.Printf("db.go : Error inserting key-value pair: %v", err)
// 		return fmt.Errorf("error inserting key-value pair: %v", err)
// 	}
//
// 	// Commit transaction - this forces fsync
// 	err = tx.Commit()
// 	if err != nil {
// 		return fmt.Errorf("error committing transaction: %v", err)
// 	}
//
// 	return nil
// }
//
// // Super aggressive insert - forces checkpoint after every insert
// func DB_insert_max_disk(key string, value string) error {
// 	err := DB_insert(key, value)
// 	if err != nil {
// 		return err
// 	}
//
// 	// Force checkpoint - this will massively increase disk writes
// 	_, _ = db.Exec("CHECKPOINT")
//
// 	return nil
// }
//
// func DB_get(key string) (string, error) {
// 	// log.Printf("db.go : Retrieving value for key: %s from db", key)
//
// 	get_query := `SELECT value FROM kvstore WHERE key = $1;`
// 	var value string
// 	err := db.QueryRow(get_query, key).Scan(&value)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return "", fmt.Errorf("key not found")
// 		}
// 		return "", fmt.Errorf("error retrieving value: %v", err)
// 	}
// 	return value, nil
// }
//
// func DB_delete(key string) (string, error) {
// 	// log.Printf("db.go : Deleting key: %s", key)
//
// 	tx, err := db.Begin()
// 	if err != nil {
// 		return "", fmt.Errorf("error beginning transaction: %v", err)
// 	}
// 	defer tx.Rollback()
//
// 	_, err = tx.Exec("SET LOCAL synchronous_commit TO on")
// 	if err != nil {
// 		return "", fmt.Errorf("error setting synchronous_commit: %v", err)
// 	}
//
// 	delete_query := `DELETE FROM kvstore WHERE key = $1;`
// 	var result sql.Result
// 	result, err = tx.Exec(delete_query, key)
// 	if err != nil {
// 		return "", fmt.Errorf("error deleting key-value pair: %v", err)
// 	}
//
// 	rowsAffected, err := result.RowsAffected()
// 	if err != nil {
// 		return "", fmt.Errorf("error getting rows affected: %v", err)
// 	}
//
// 	if rowsAffected == 0 {
// 		// log.Printf("db.go : Key %s not found in database", key)
// 		return "key not found", nil
// 	}
//
// 	err = tx.Commit()
// 	if err != nil {
// 		return "", fmt.Errorf("error committing transaction: %v", err)
// 	}
//
// 	return "key deleted", nil
// }
//
