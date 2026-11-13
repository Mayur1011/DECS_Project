package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/mayur/kv_load_tester/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type ReplogEntry struct {
	ID    int64
	Op    string
	Key   string
	Value string
}

var (
	primary, replica *sql.DB
	statusMu sync.RWMutex
	lastID   int64
	lastSync time.Time
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("[syncer] error loading .env file: %v", err)
	}
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	// connect to the primary database, as we need to read it to get the latest data and update the replica
	pp, _ := strconv.Atoi(os.Getenv("POSTGRES_PORT"))
	var err error
	primary, err = database.Connect(os.Getenv("POSTGRES_HOST"), pp, user, password, dbname)
	if err != nil {
		log.Fatalf("[syncer] failed to connect to primary: %v", err)
	}
	defer primary.Close()

	log.Println("[replicasync] Connected to primary database, starting sync...")

	// connect the the replica database
	rp, _ := strconv.Atoi(os.Getenv("POSTGRES_REPLICA_PORT"))
	replica, err = database.Connect(os.Getenv("POSTGRES_REPLICA_HOST"), rp, user, password, dbname)
	if err != nil {
		log.Fatalf("[syncer] failed to connect to replica: %v", err)
	}
	defer replica.Close()

	if err := setupReplica(); err != nil {
		log.Fatalf("[syncer] failed to setup replica schema: %v", err)
	}
	// get the lastest replog id from sync_state, so we can resume from where we left off
	loadProgress()

	interval := 5 * time.Second
	if v := os.Getenv("SYNC_INTERVAL_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			interval = time.Duration(ms) * time.Millisecond
		}
	}
	port := os.Getenv("SYNCER_PORT")
	if port == "" {
		port = "8090"
	}
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/replica-status", replicaStatusHandler)
		log.Printf("[syncer] status server on :%s", port)
		http.ListenAndServe(":"+port, mux)
	}()

	log.Printf("[syncer] syncing every %s, resuming from replog id %d", interval, lastID)
	for range time.Tick(interval) {
		if err := syncOnce(); err != nil {
			log.Printf("[syncer] sync iteration failed: %v", err)
		}
	}
}
func setupReplica() error {
	// create a same table as our primary kvstore.
	create_kvstore := `
	CREATE TABLE IF NOT EXISTS kvstore (
		key VARCHAR(256) PRIMARY KEY,
		value TEXT NOT NULL
	);`
	if _, err := replica.Exec(create_kvstore); err != nil {
		return fmt.Errorf("create kvstore on replica: %v", err)
	}
	log.Println("[replicasync] created kvstore table on replica")
	// the replica syncer should know where it stopped last time, so we store the last_replog_id in sync_state
	// state_key = 'last_replog_id'
	// state_value = highest replog id already applied to the replica
	// so when the syncer restarts, it can resume from this value (and not read the wholse log from start)
	create_state := `
	CREATE TABLE IF NOT EXISTS sync_state (
		state_key   VARCHAR(64) PRIMARY KEY,
		state_value BIGINT NOT NULL
	);`
	if _, err := replica.Exec(create_state); err != nil {
		return fmt.Errorf("create sync_state on replica: %v", err)
	}
	return nil
}

func loadProgress() {
	var id sql.NullInt64
	err := replica.QueryRow(
		"SELECT state_value FROM sync_state WHERE state_key = 'last_replog_id'").Scan(&id)
	// fallback if not row/error just read the replog from beginning and apply the changes..
	if err != nil {
		if err == sql.ErrNoRows {
			lastID = 0
			return
		}
		log.Printf("[syncer] could not read sync_state (starting from 0): %v", err)
		lastID = 0
		return
	}
	if id.Valid {
		lastID = id.Int64
	}
	log.Printf("[syncer] resumed from replog id %d", lastID)
}

func syncOnce() error {
	// get all the rows from the primary's replog that have not been applied to the replica
	rows, err := primary.Query("SELECT id, op, key, value FROM replog WHERE id > $1 ORDER BY id", lastID)
	if err != nil {
		return fmt.Errorf("reading replog: %v", err)
	}
	defer rows.Close()

	var entries []ReplogEntry
	for rows.Next() {
		var e ReplogEntry
		if err := rows.Scan(&e.ID, &e.Op, &e.Key, &e.Value); err != nil {
			return fmt.Errorf("scanning replog: %v", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating replog: %v", err)
	}
	if len(entries) == 0 {
		return nil
	}

	tx, err := replica.Begin()
	if err != nil {
		return fmt.Errorf("begin replica txn: %v", err)
	}
	defer tx.Rollback()

	for _, e := range entries {
		switch e.Op {
		case "upsert":
			_, err = tx.Exec(
				`INSERT INTO kvstore (key, value) VALUES ($1, $2)
				 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, e.Key, e.Value)
		case "delete":
			_, err = tx.Exec(`DELETE FROM kvstore WHERE key = $1`, e.Key)
		default:
			log.Printf("[replicasync] unknown op %q, skipping", e.Op)
		}
		if err != nil {
			return fmt.Errorf("applying op id=%d op=%s key=%s: %v", e.ID, e.Op, e.Key, err)
		}
	}

	newLast := entries[len(entries)-1].ID
	if _, err := tx.Exec(
		`INSERT INTO sync_state (state_key, state_value) VALUES ('last_replog_id', $1)
		 ON CONFLICT (state_key) DO UPDATE SET state_value = EXCLUDED.state_value`, newLast); err != nil {
		return fmt.Errorf("updating sync_state: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replica txn: %v", err)
	}

	statusMu.Lock()
	lastID = newLast
	lastSync = time.Now()
	statusMu.Unlock()

	log.Printf("[syncer] applied %d ops, replog id now %d", len(entries), newLast)
	return nil
}

func replicaStatusHandler(w http.ResponseWriter, r *http.Request) {
	statusMu.RLock()
	defer statusMu.RUnlock()

	var pending int64
	if err := primary.QueryRow("SELECT count(*) FROM replog WHERE id > $1", lastID).Scan(&pending); err != nil {
		pending = -1
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"last_synced_replog_id": lastID,
		"last_sync_time":        lastSync,
		"replica_lag_ops":       pending,
		"freshness":             time.Since(lastSync).String(),
	})
}