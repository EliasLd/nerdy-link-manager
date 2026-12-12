package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/EliasLd/nerdy-link-manager/config"
	_ "github.com/mattn/go-sqlite3"
)

// Number of backups kept after each successful run, oldest deleted first.
const backupRetention = 7

// runBackup writes a consistent snapshot of the database to $DATA_DIR/backups
// and prunes old files. VACUUM INTO is a single statement that copies an open
// database, so it is safe to run while the server is serving.
func runBackup(cfg *config.Config) {
	dir := filepath.Join(cfg.DataDir, "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatalf("[ERROR] Failed to create backup directory: %v", err)
	}

	if _, err := os.Stat(cfg.DBPath); err != nil {
		log.Fatalf("[ERROR] Database file not found: %v", err)
	}

	target := filepath.Join(dir, fmt.Sprintf("nerdy_link_manager-%s.db", time.Now().Format("20060102-150405")))

	source, err := sql.Open("sqlite3", cfg.DBPath)
	if err != nil {
		log.Fatalf("[ERROR] Failed to open database: %v", err)
	}
	defer source.Close()

	// Wait up to 5s instead of failing instantly when the server is writing.
	if _, err := source.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		log.Fatalf("[ERROR] Failed to open database: %v", err)
	}

	if _, err := source.Exec(`VACUUM INTO ?`, target); err != nil {
		log.Fatalf("[ERROR] Failed to backup database: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		log.Fatalf("[ERROR] Failed to stat backup: %v", err)
	}
	log.Printf("[INFO] Backup written to %s (%s)", target, humanSize(info.Size()))

	pruneBackups(dir)
}

// pruneBackups deletes backups past the retention count. Timestamped names
// order chronologically, so the list sorts oldest first.
func pruneBackups(dir string) {
	backups, err := filepath.Glob(filepath.Join(dir, "nerdy_link_manager-*.db"))
	if err != nil {
		log.Printf("[WARN] Failed to list backups: %v", err)
		return
	}

	sort.Strings(backups)

	outdated := len(backups) - backupRetention
	if outdated <= 0 {
		return
	}

	for _, path := range backups[:outdated] {
		if err := os.Remove(path); err != nil {
			log.Printf("[WARN] Failed to remove old backup %s: %v", path, err)
			continue
		}
		log.Printf("[INFO] Removed old backup %s", filepath.Base(path))
	}
}

func humanSize(size int64) string {
	const KiB = 1024
	switch {
	case size > KiB*KiB:
		return fmt.Sprintf("%.1f MiB", float64(size)/(KiB*KiB))
	case size > KiB:
		return fmt.Sprintf("%.1f KiB", float64(size)/KiB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}
