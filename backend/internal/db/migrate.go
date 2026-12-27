package db

import (
	"embed"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

//go:embed migrations/*.up.sql
var migrationFS embed.FS

const appliedMigrationsDDL = `
CREATE TABLE IF NOT EXISTS applied_migrations (
	name TEXT PRIMARY KEY,
	applied_at TEXT NOT NULL
);`

// SQLite errors meaning a statement collides with something already in the
// schema. Databases predating the runner (migrations applied by hand) replay
// every pending file against them; a collision means the file already ran.
var schemaCollisions = []string{
	"already exists",
	"duplicate column name",
}

// Migrate brings the database schema up to date.
//
// With autoApply, pending migration files are applied in one transaction
// each. Without it, nothing is written and pending migrations are only
// reported, for operators who apply them by hand.
func (d *Database) Migrate(autoApply bool) error {
	names, err := migrationNames()
	if err != nil {
		return err
	}

	if !autoApply {
		return d.reportPending(names)
	}

	if _, err := d.DB.Exec(appliedMigrationsDDL); err != nil {
		return fmt.Errorf("create applied_migrations: %w", err)
	}

	recorded, err := d.recordedMigrations()
	if err != nil {
		return err
	}

	for _, name := range names {
		if recorded[name] {
			continue
		}
		if err := d.applyMigration(name); err != nil {
			return err
		}
	}

	log.Printf("[INFO] database up to date (%d migrations)", len(names))
	return nil
}

// applyMigration runs one file inside a transaction, recording it in
// applied_migrations as part of the same commit so a half-applied migration
// can never be counted as applied.
func (d *Database) applyMigration(name string) error {
	sqlFile, err := migrationFS.ReadFile("migrations/" + name)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", name, err)
	}

	tx, err := d.DB.Begin()
	if err != nil {
		return fmt.Errorf("start transaction for %s: %w", name, err)
	}

	if _, err := tx.Exec(string(sqlFile)); err != nil {
		_ = tx.Rollback()
		if isSchemaCollision(err) {
			return d.recordOnly(name, err)
		}
		return fmt.Errorf("migration %s failed: %w", name, err)
	}

	if _, err := tx.Exec(`INSERT INTO applied_migrations (name, applied_at) VALUES (?, ?)`,
		name, time.Now().UTC().Format(time.RFC3339)); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("record migration %s: %w", name, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", name, err)
	}

	log.Printf("[INFO] applied migration %s", name)
	return nil
}

// recordOnly baselines a migration that already ran on a database predating
// the runner: the DDL collides with existing objects, so the transaction is
// rolled back and the file is marked as applied without re-running it.
func (d *Database) recordOnly(name string, cause error) error {
	log.Printf("[WARN] migration %s already applied, recording only (%v)", name, cause)

	if _, err := d.DB.Exec(`INSERT INTO applied_migrations (name, applied_at) VALUES (?, ?)`,
		name, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("record migration %s: %w", name, err)
	}
	return nil
}

// reportPending is the manual mode path: it touches nothing and only tells
// the operator what is outstanding.
func (d *Database) reportPending(names []string) error {
	var count int
	if err := d.DB.QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'applied_migrations'`,
	).Scan(&count); err != nil {
		return fmt.Errorf("check applied_migrations: %w", err)
	}

	recorded := make(map[string]bool)
	if count > 0 {
		var err error
		if recorded, err = d.recordedMigrations(); err != nil {
			return err
		}
	}

	pending := make([]string, 0, len(names))
	for _, name := range names {
		if !recorded[name] {
			pending = append(pending, name)
		}
	}

	if len(pending) == 0 {
		log.Println("[INFO] database up to date (manual mode)")
		return nil
	}

	for _, name := range pending {
		log.Printf("[WARN] migration %s pending (manual mode)", name)
	}
	log.Println("[INFO] apply them by hand, or set MIGRATIONS_AUTO_APPLY=true to enable auto-apply")
	return nil
}

func (d *Database) recordedMigrations() (map[string]bool, error) {
	rows, err := d.DB.Query(`SELECT name FROM applied_migrations`)
	if err != nil {
		return nil, fmt.Errorf("read applied_migrations: %w", err)
	}
	defer rows.Close()

	recorded := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan applied_migrations: %w", err)
		}
		recorded[name] = true
	}
	return recorded, rows.Err()
}

func isSchemaCollision(err error) bool {
	msg := strings.ToLower(err.Error())
	for _, marker := range schemaCollisions {
		if strings.Contains(msg, marker) {
			return true
		}
	}
	return false
}

// migrationNames lists the embedded files sorted by name, which sort
// chronologically (NNNNNN_ prefixes).
func migrationNames() ([]string, error) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
