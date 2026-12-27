package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func Connect(host string, port int, user string, password string, dbname string) (*sql.DB, error) {
	psql_info := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	// it creates the connection pool internally, it does not create actual connections until they are needed. So this is a lightweight operation.
	conn, err := sql.Open("postgres", psql_info)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %v", err)
	}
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
	return nil
}


// the insert in kvstore and log commit should be done atomically (one txn)
func DB_insert(key string, value string) error {
	txn, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error in db insert %v", err)
	}
	defer txn.Rollback()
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

func DB_get(key string) (string, error) {
	get_query := `SELECT value FROM kvstore WHERE key = $1;`

	var value string
	if err := db.QueryRow(get_query, key).Scan(&value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", sql.ErrNoRows
		}
		return "", fmt.Errorf("error retrieving value: %v", err)
	}
	return value, nil
}

func DB_delete(key string) (string, error) {
	txn, err := db.Begin()
	if err != nil {
		return "", fmt.Errorf("error in db delete %v", err);
	}
	defer txn.Rollback()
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

	return "key deleted", nil
}
