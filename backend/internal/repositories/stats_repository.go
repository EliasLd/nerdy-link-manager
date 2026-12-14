package repositories

import (
	"context"
	"database/sql"
	"time"
)

type ClicksPoint struct {
	Date   string `json:"date"`
	Clicks int64  `json:"clicks"`
}

type StatsRepository interface {
	TotalClicks(ctx context.Context, userID int64) (int64, error)
	ClicksOverTime(ctx context.Context, userID int64, fromDate string) ([]ClicksPoint, error)
	TopLinks(ctx context.Context, userID int64, limit int) ([]LinkWithStats, error)
}

type sqliteStatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) StatsRepository {
	return &sqliteStatsRepository{db: db}
}

// parseClickTimestamp reads a clicked_at value coming back from an
// expression like MAX(), where the driver cannot infer the DATETIME
// column type and hands over its raw text.
func parseClickTimestamp(ns sql.NullString) *time.Time {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339} {
		if t, err := time.Parse(layout, ns.String); err == nil {
			return &t
		}
	}
	return nil
}

func (r *sqliteStatsRepository) TotalClicks(ctx context.Context, userID int64) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM link_clicks lc
		JOIN links l ON l.id = lc.link_id
		WHERE l.user_id = ?
	`, userID).Scan(&total)
	return total, err
}

// ClicksOverTime returns per-day counts for days >= fromDate (UTC date,
// matching the CURRENT_TIMESTAMP storage of clicked_at).
func (r *sqliteStatsRepository) ClicksOverTime(ctx context.Context, userID int64, fromDate string) ([]ClicksPoint, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT date(lc.clicked_at) AS day, COUNT(*) AS clicks
		FROM link_clicks lc
		JOIN links l ON l.id = lc.link_id
		WHERE l.user_id = ? AND date(lc.clicked_at) >= date(?)
		GROUP BY day
		ORDER BY day ASC
	`, userID, fromDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []ClicksPoint{}
	for rows.Next() {
		var p ClicksPoint
		if err := rows.Scan(&p.Date, &p.Clicks); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, rows.Err()
}

func (r *sqliteStatsRepository) TopLinks(ctx context.Context, userID int64, limit int) ([]LinkWithStats, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			l.id, l.title, l.url, l.description, l.folder_id, l.custom_icon, l.favicon_url, l.created_at, l.updated_at,
			COUNT(lc.id) as click_count,
			MAX(lc.clicked_at) as clicks_last_at
		FROM links l
		JOIN link_clicks lc ON l.id = lc.link_id
		WHERE l.user_id = ?
		GROUP BY l.id
		HAVING COUNT(lc.id) > 0
		ORDER BY click_count DESC, l.title ASC
		LIMIT ?
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []LinkWithStats{}
	for rows.Next() {
		var linkStats LinkWithStats
		var description sql.NullString
		var folderIDNull sql.NullInt64
		var customIcon sql.NullString
		var faviconURL sql.NullString
		var lastClickedAt sql.NullString

		if err := rows.Scan(
			&linkStats.ID,
			&linkStats.Title,
			&linkStats.URL,
			&description,
			&folderIDNull,
			&customIcon,
			&faviconURL,
			&linkStats.CreatedAt,
			&linkStats.UpdatedAt,
			&linkStats.ClickCount,
			&lastClickedAt,
		); err != nil {
			return nil, err
		}

		if description.Valid {
			linkStats.Description = &description.String
		}
		if folderIDNull.Valid {
			linkStats.FolderID = &folderIDNull.Int64
		}
		if customIcon.Valid {
			linkStats.CustomIcon = &customIcon.String
		}
		if faviconURL.Valid {
			linkStats.FaviconURL = &faviconURL.String
		}
		linkStats.LastClickedAt = parseClickTimestamp(lastClickedAt)

		links = append(links, linkStats)
	}

	return links, rows.Err()
}
