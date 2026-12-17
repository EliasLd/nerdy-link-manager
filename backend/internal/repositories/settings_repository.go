package repositories

import (
	"context"
	"database/sql"
)

type SettingsRepository interface {
	// GetAll returns the user's stored settings; a key never saved is
	// simply absent, leaving the client defaults in charge.
	GetAll(ctx context.Context, userID int64) (map[string]string, error)

	// Set upserts a single setting value.
	Set(ctx context.Context, userID int64, key, value string) error
}

type sqliteSettingsRepository struct {
	db *sql.DB
}

func NewSettingsRepository(db *sql.DB) SettingsRepository {
	return &sqliteSettingsRepository{db: db}
}

func (r *sqliteSettingsRepository) GetAll(ctx context.Context, userID int64) (map[string]string, error) {
	settings := map[string]string{}

	rows, err := r.db.QueryContext(ctx, `SELECT key, value FROM user_settings WHERE user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		settings[key] = value
	}

	return settings, rows.Err()
}

func (r *sqliteSettingsRepository) Set(ctx context.Context, userID int64, key, value string) error {
	query := `
		INSERT INTO user_settings(user_id, key, value)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value
	`
	_, err := r.db.ExecContext(ctx, query, userID, key, value)
	return err
}
