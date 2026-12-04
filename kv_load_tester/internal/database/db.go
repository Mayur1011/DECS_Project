package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	// _ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func Connect(host string, port int, user string, password string, dbname string) (*sql.DB, error) {
	psql_info := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	log.Println("db.go : Connecting to database, ", psql_info)
	// it creates the connection pool internally, it does not create actual connections until they are needed. So this is a lightweight operation.
	conn, err := sql.Open("postgres", psql_info)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %v", err)
	}
	// db.SetMaxOpenConns(200)
	// db.SetMaxIdleConns(50)
	conn.SetMaxOpenConns(20)               // hard cap, extra requests queue inside Go
	conn.SetMaxIdleConns(20)               // connections are reused, not closed and reopened
	conn.SetConnMaxLifetime(30 * time.Minute)
	err = conn.Ping()
	if err != nil {
		return nil, fmt.Errorf("error connecting to the database: %v", err)
	}
	return conn, nil
}

func DB_connect(host string, port int, user string, password string, dbname string) error {
	var err error
	db, err = Connect(host, port, user, password, dbname)
	return err
}

func DBClose() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

func DB_create_table() error {
	create_table_query := `
	CREATE TABLE IF NOT EXISTS kvstore (
		key VARCHAR(256) PRIMARY KEY,
		value TEXT NOT NULL
	);`
	if _, err := db.Exec(create_table_query); err != nil {
		return fmt.Errorf("error creating table: %v", err)
	}
	// log.Println("db.go : Table 'kvstore' created or already exists")

	// replication
	// every change to the primary is logged here in replication log
	// id - auto incrementing, so the syncer can check (WHERE id > last_id), so only new rows are read and not the whole log from start
	// op - insert/delete
	// key/value - the new key/value pair that was inserted or deleted
	create_replog_query := `
	CREATE TABLE IF NOT EXISTS replog (
		id BIGSERIAL PRIMARY KEY,
		op TEXT NOT NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL
	);`
	if _, err := db.Exec(create_replog_query); err != nil {
		return fmt.Errorf("error creating replication log table: %v", err)
	}
	// TRUNCATE (without RESTART IDENTITY) keeps replog ids monotonic, so the syncer's resume point stays valid across resets.
	truncate_table_query := `TRUNCATE TABLE kvstore, replog;`
	// Exec is synchronous call
	if _, err := db.Exec(truncate_table_query); err != nil {
		return fmt.Errorf("error truncating table: %v", err)
	}
	// log.Println("db.go : Table 'kvstore' truncated")
	return nil
}


// the insert in kvstore and log commit should be done atomically (one txn)
func DB_insert(key string, value string) error {
	txn, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error in db insert %v", err)
	}
	defer txn.Rollback()
	// log.Printf("db.go : Inserting key: %s with value length: %d", key, len(value))
	insert_query := `
	INSERT INTO kvstore (key, value)
	VALUES ($1, $2)
	ON CONFLICT (key)
	DO UPDATE SET value = EXCLUDED.value;`

	// I need to ensuer that the kv pair is stored in the disk before returning
	if _, err := txn.Exec(insert_query, key, value); err != nil {
		log.Printf("db.go : Error inserting key-value pair: %v", err)
		return fmt.Errorf("Error inserting key-value pair: %v", err)
	}
	insert_replog_query := `
	INSERT INTO replog (op, key, value)
	VALUES ($1, $2, $3);`
	if _, err := txn.Exec(insert_replog_query, "upsert", key, value); err != nil {
		log.Printf("db.go : Error inserting replication log: %v", err)
		return fmt.Errorf("Error inserting replication log: %v", err)
	}
	if err := txn.Commit(); err != nil {
		return fmt.Errorf("Error committing transaction: %v", err)
	}
	return nil
}

// func DB_insert(db *sql.DB, key string, value string) error {
// 	log.Printf("db.go : Inserting key: %s with value length: %d", key, len(value))

// 	_, err := db.Exec("SET LOCAL synchronous_commit = on;")
// 	if err != nil {
// 		return fmt.Errorf("failed to set synchronous_commit: %v", err)
// 	}

// 	if _, err := db.Exec("BEGIN;"); err != nil {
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

// 	if _, err := db.Exec("COMMIT;"); err != nil {
// 		db.Exec("ROLLBACK;")
// 		return fmt.Errorf("commit failed: %v", err)
// 	}

// 	return nil
// }

func DB_get(key string) (string, error) {
	// log.Printf("db.go : Retrieving value for key: %s from db", key)
	get_query := `SELECT value FROM kvstore WHERE key = $1;`

	var value string
	if err := db.QueryRow(get_query, key).Scan(&value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", sql.ErrNoRows
			// return "", fmt.Errorf("key not found")
		}
		return "", fmt.Errorf("error retrieving value: %v", err)
	}
	return value, nil
}

// func DB_delete(key string) error {
// 	log.Printf("db.go : Deleting key: %s", key)
// 	delete_query := `DELETE FROM kvstore WHERE key = $1;`
//
// 	_, err := db.Exec(delete_query, key)
// 	if err != nil {
// 		return fmt.Errorf("error deleting key-value pair: %v", err)
// 	}
//
// 	// Delete from cache
// 	return nil
// }

func DB_delete(key string) (string, error) {
	txn, err := db.Begin()
	if err != nil {
		return "", fmt.Errorf("error in db delete %v", err);
	}
	defer txn.Rollback()
	// log.Printf("db.go : Deleting key: %s", key)
	delete_query := `DELETE FROM kvstore WHERE key = $1;`

	result, err := txn.Exec(delete_query, key)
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

	insert_replog_query := `
	INSERT INTO replog (op, key, value)
	VALUES ($1, $2, $3);`
	_, err = txn.Exec(insert_replog_query, "delete", key, "")
	if err != nil {
		return "", fmt.Errorf("error inserting replication log: %v", err)
	}

	err = txn.Commit()
	if err != nil {
		return "", fmt.Errorf("error committing transaction: %v", err)
	}

	// log.Printf("db.go : Key %s deleted successfully", key)
	return "key deleted", nil
}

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
// 	// CRITICAL: Limit connections to reduce CPU contention
// 	// Use fewer connections than threads to create queuing
// 	db.SetMaxOpenConns(10) // Much lower than your thread count
// 	db.SetMaxIdleConns(10)
// 	db.SetConnMaxLifetime(0)
// 	db.SetConnMaxIdleTime(0)
//
// 	err = db.Ping()
// 	if err != nil {
// 		return fmt.Errorf("error connecting to the database: %v", err)
// 	}
//
// 	log.Println("Database connected with limited connection pool for disk-bound workload")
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
//
// 	truncate_table_query := `TRUNCATE TABLE kvstore;`
// 	_, err = db.Exec(truncate_table_query)
// 	if err != nil {
// 		return fmt.Errorf("error truncating table: %v", err)
// 	}
//
// 	return nil
// }
//
// // DISK-BOUND INSERT: Forces synchronous disk writes
// func DB_insert(key string, value string) error {
// 	tx, err := db.Begin()
// 	if err != nil {
// 		return fmt.Errorf("error beginning transaction: %v", err)
// 	}
// 	defer tx.Rollback()
//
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
// 	// Insert 20 copies of the same data
// 	// More threads = more total inserts = more disk I/O
// 	for i := 0; i < 20; i++ {
// 		suffixKey := fmt.Sprintf("%s_%d", key, i)
// 		_, err = tx.Exec(insert_query, suffixKey, value)
// 		if err != nil {
// 			return fmt.Errorf("error inserting key-value pair: %v", err)
// 		}
// 	}
//
// 	err = tx.Commit()
// 	if err != nil {
// 		return fmt.Errorf("error committing transaction: %v", err)
// 	}
//
// 	return nil
// }
//
// // EXTREME DISK-BOUND: Forces checkpoint after every insert
// // WARNING: This will be VERY slow but maximizes disk writes
// func DB_insert_extreme_disk(key string, value string) error {
// 	err := DB_insert(key, value)
// 	if err != nil {
// 		return err
// 	}
//
// 	// Force immediate checkpoint - flushes all dirty buffers to disk
// 	_, _ = db.Exec("CHECKPOINT")
//
// 	return nil
// }
//
// func DB_get(key string) (string, error) {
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
// 	result, err := tx.Exec(delete_query, key)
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
