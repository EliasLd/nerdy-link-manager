package repositories

import (
	"context"
	"database/sql"
)

// LinkRef is the minimal link shape the health checker needs; it spans all
// users when the background sweep asks, so it carries user_id alongside.
type LinkRef struct {
	ID     int64
	UserID int64
	URL    string
}

type HealthRepository interface {
	// LinksToCheck lists the links to examine; userID nil = every user
	// (background sweep), otherwise just one user (manual check).
	LinksToCheck(ctx context.Context, userID *int64) ([]LinkRef, error)

	// SaveResult overwrites the link's health state; last_checked_at is
	// stamped by the query itself.
	SaveResult(ctx context.Context, linkID int64, status string) error
}

type sqliteHealthRepository struct {
	db *sql.DB
}

func NewHealthRepository(db *sql.DB) HealthRepository {
	return &sqliteHealthRepository{db: db}
}

func (r *sqliteHealthRepository) LinksToCheck(ctx context.Context, userID *int64) ([]LinkRef, error) {
	query := `SELECT id, user_id, url FROM links`
	args := []any{}
	if userID != nil {
		query += ` WHERE user_id = ?`
		args = append(args, *userID)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []LinkRef{}
	for rows.Next() {
		var ref LinkRef
		if err := rows.Scan(&ref.ID, &ref.UserID, &ref.URL); err != nil {
			return nil, err
		}
		links = append(links, ref)
	}

	return links, rows.Err()
}

func (r *sqliteHealthRepository) SaveResult(ctx context.Context, linkID int64, status string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE links
		SET last_status = ?, last_checked_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, linkID)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}
