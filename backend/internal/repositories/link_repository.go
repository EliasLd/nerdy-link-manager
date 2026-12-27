package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrUnknownIDs = errors.New("reorder refers to unknown or foreign ids")

// dbRunner lets shared helpers run on both *sql.DB and *sql.Tx.
type dbRunner interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// nextLinkPosition computes the position of a link added to the top of its
// container: one below the current minimum, or 0 when the container is empty.
func nextLinkPosition(ctx context.Context, runner dbRunner, userID int64, folderID *int64) (int64, error) {
	q := `SELECT MIN(position) FROM links WHERE user_id = ?`
	args := []any{userID}
	if folderID != nil {
		q += ` AND folder_id = ?`
		args = append(args, *folderID)
	}

	var minPos sql.NullInt64
	if err := runner.QueryRowContext(ctx, q, args...).Scan(&minPos); err != nil {
		return 0, err
	}
	if !minPos.Valid {
		return 0, nil
	}
	return minPos.Int64 - 1, nil
}

// nullInt64Equals compares a stored folder_id (which may be NULL) with a
// target *int64 (nil meaning loose links).
func nullInt64Equals(n sql.NullInt64, v *int64) bool {
	if !n.Valid {
		return v == nil
	}
	return v != nil && n.Int64 == *v
}

type Link struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`

	Description *string   `json:"description,omitempty"`
	FolderID    *int64    `json:"folder_id,omitempty"`
	CustomIcon  *string   `json:"custom_icon,omitempty"`
	FaviconURL  *string   `json:"favicon_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Health checker state, nil until the link was checked for the first
	// time (last_status holds the HTTP code or a failure name like
	// "timeout", "dns", "blocked")
	LastStatus    *string    `json:"last_status,omitempty"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
}

type LinkWithStats struct {
	Link
	ClickCount    int64      `json:"click_count"`
	LastClickedAt *time.Time `json:"clicks_last_at,omitempty"`
}

type LinkRepository interface {
	Create(ctx context.Context, userID int64, title, url string, description *string, folderID *int64, customIcon *string, faviconURL *string) (*Link, error)
	FindByID(ctx context.Context, userID int64, id int64) (*Link, error)
	FindAll(ctx context.Context, userID int64, folderID *int64) ([]Link, error)
	Update(ctx context.Context, userID int64, id int64, title, url string, description *string, folderID *int64, customIcon *string, faviconURL *string) (*Link, error)
	Delete(ctx context.Context, userID int64, id int64) error

	RecordClick(ctx context.Context, userID int64, linkID int64) error
	GetLinkStats(ctx context.Context, userID int64, linkID int64) (*LinkWithStats, error)
	GetAllLinksWithStats(ctx context.Context, userID int64, folderID *int64) ([]LinkWithStats, error)

	// Reorder assigns positions 0..n-1 following orderedIDs and moves every
	// link into the destination container (folderID nil = loose links).
	Reorder(ctx context.Context, userID int64, folderID *int64, orderedIDs []int64) error

	// BulkMove and BulkDelete power the dashboard's selection actions:
	// both skip unknown or foreign ids silently and return only how many
	// rows they actually touched.
	BulkMove(ctx context.Context, userID int64, ids []int64, folderID *int64) (int64, error)
	BulkDelete(ctx context.Context, userID int64, ids []int64) (int64, error)
}

type sqliteLinkRepository struct {
	db *sql.DB
}

func NewLinkRepository(db *sql.DB) LinkRepository {
	return &sqliteLinkRepository{db: db}
}

func (r *sqliteLinkRepository) Create(ctx context.Context, userID int64, title, url string, description *string, folderID *int64, customIcon *string, faviconURL *string) (*Link, error) {
	query := `
		INSERT INTO links(title, url, description, user_id, folder_id, custom_icon, favicon_url, position)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	// New links land on top of their container; the position read and the
	// insert share one transaction so two concurrent creates cannot pick
	// the same slot
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	position, err := nextLinkPosition(ctx, tx, userID, folderID)
	if err != nil {
		return nil, err
	}

	result, err := tx.ExecContext(ctx, query, title, url, description, userID, folderID, customIcon, faviconURL, position)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByID(ctx, userID, id)
}

func (r *sqliteLinkRepository) FindByID(ctx context.Context, userID int64, id int64) (*Link, error) {
	query := `
		SELECT id, title, url, description, folder_id, custom_icon, favicon_url, created_at, updated_at, last_status, last_checked_at
		FROM links
		WHERE id = ? AND user_id = ?
	`
	row := r.db.QueryRowContext(ctx, query, id, userID)

	var link Link
	var description sql.NullString
	var folderID sql.NullInt64
	var customIcon sql.NullString
	var faviconURL sql.NullString
	var lastStatus sql.NullString
	var lastCheckedAt sql.NullTime

	err := row.Scan(&link.ID, &link.Title, &link.URL, &description, &folderID, &customIcon, &faviconURL, &link.CreatedAt, &link.UpdatedAt, &lastStatus, &lastCheckedAt)
	if err != nil {
		return nil, err
	}

	if description.Valid {
		link.Description = &description.String
	}
	if folderID.Valid {
		link.FolderID = &folderID.Int64
	}
	if customIcon.Valid {
		link.CustomIcon = &customIcon.String
	}
	if faviconURL.Valid {
		link.FaviconURL = &faviconURL.String
	}
	if lastStatus.Valid {
		link.LastStatus = &lastStatus.String
	}
	if lastCheckedAt.Valid {
		link.LastCheckedAt = &lastCheckedAt.Time
	}

	return &link, nil
}

// Retrieves all links, sorted by creation date DESC
func (r *sqliteLinkRepository) FindAll(ctx context.Context, userID int64, folderID *int64) ([]Link, error) {
	query := `
		SELECT id, title, url, description, folder_id, custom_icon, favicon_url, created_at, updated_at, last_status, last_checked_at
		FROM links
		WHERE user_id = ?
	`
	args := []any{userID}

	if folderID != nil {
		query += ` AND folder_id = ?`
		args = append(args, *folderID)
	}

	query += ` ORDER BY position ASC, created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []Link{}

	for rows.Next() {
		var link Link
		var description sql.NullString
		var folderIDNull sql.NullInt64
		var customIcon sql.NullString
		var faviconURL sql.NullString
		var lastStatus sql.NullString
		var lastCheckedAt sql.NullTime

		err := rows.Scan(&link.ID, &link.Title, &link.URL, &description, &folderIDNull, &customIcon, &faviconURL, &link.CreatedAt, &link.UpdatedAt, &lastStatus, &lastCheckedAt)
		if err != nil {
			return nil, err
		}

		if description.Valid {
			link.Description = &description.String
		}
		if folderIDNull.Valid {
			link.FolderID = &folderIDNull.Int64
		}
		if customIcon.Valid {
			link.CustomIcon = &customIcon.String
		}
		if faviconURL.Valid {
			link.FaviconURL = &faviconURL.String
		}
		if lastStatus.Valid {
			link.LastStatus = &lastStatus.String
		}
		if lastCheckedAt.Valid {
			link.LastCheckedAt = &lastCheckedAt.Time
		}

		links = append(links, link)
	}

	return links, rows.Err()
}

func (r *sqliteLinkRepository) Update(ctx context.Context, userID int64, id int64, title, url string, description *string, folderID *int64, customIcon *string, faviconURL *string) (*Link, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// A link moving to another container lands on top of it
	var currentFolderID sql.NullInt64
	if err := tx.QueryRowContext(ctx,
		`SELECT folder_id FROM links WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&currentFolderID); err != nil {
		return nil, err
	}

	query := `
		UPDATE links
		SET title = ?, url = ?, description = ?, folder_id = ?, custom_icon = ?, favicon_url = ?, updated_at = CURRENT_TIMESTAMP
	`
	args := []any{title, url, description, folderID, customIcon, faviconURL}

	if !nullInt64Equals(currentFolderID, folderID) {
		position, err := nextLinkPosition(ctx, tx, userID, folderID)
		if err != nil {
			return nil, err
		}
		query += `, position = ?`
		args = append(args, position)
	}

	query += ` WHERE id = ? AND user_id = ?`
	args = append(args, id, userID)

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByID(ctx, userID, id)
}

// Deletes a link (Cascade deletes its clicks too)
func (r *sqliteLinkRepository) Delete(ctx context.Context, userID int64, id int64) error {
	query := `DELETE FROM links WHERE id = ? AND user_id = ?`
	res, err := r.db.ExecContext(ctx, query, id, userID)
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

func (r *sqliteLinkRepository) RecordClick(ctx context.Context, userID int64, linkID int64) error {
	query := `
		INSERT INTO link_clicks(link_id)
		SELECT id
		FROM links
		WHERE id = ? AND user_id = ?
	`

	result, err := r.db.ExecContext(ctx, query, linkID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// Retrieves a link with its clicks data
func (r *sqliteLinkRepository) GetLinkStats(ctx context.Context, userID int64, linkID int64) (*LinkWithStats, error) {
	query := `
		SELECT
			l.id, l.title, l.url, l.description, l.folder_id, l.custom_icon, l.favicon_url, l.created_at, l.updated_at,
			l.last_status, l.last_checked_at,
			COUNT(lc.id) as click_count,
			MAX(lc.clicked_at) as clicks_last_at
		FROM links l
		LEFT JOIN link_clicks lc ON l.id = lc.link_id
		WHERE l.id = ? AND l.user_id = ?
		GROUP BY l.id
	`

	row := r.db.QueryRowContext(ctx, query, linkID, userID)

	var linkStats LinkWithStats
	var description sql.NullString
	var folderID sql.NullInt64
	var customIcon sql.NullString
	var faviconURL sql.NullString
	var lastClickedAt sql.NullString
	var lastStatus sql.NullString
	var lastCheckedAt sql.NullTime

	err := row.Scan(
		&linkStats.ID,
		&linkStats.Title,
		&linkStats.URL,
		&description,
		&folderID,
		&customIcon,
		&faviconURL,
		&linkStats.CreatedAt,
		&linkStats.UpdatedAt,
		&lastStatus,
		&lastCheckedAt,
		&linkStats.ClickCount,
		&lastClickedAt,
	)
	if err != nil {
		return nil, err
	}

	if description.Valid {
		linkStats.Description = &description.String
	}
	if folderID.Valid {
		linkStats.FolderID = &folderID.Int64
	}
	if customIcon.Valid {
		linkStats.CustomIcon = &customIcon.String
	}
	if faviconURL.Valid {
		linkStats.FaviconURL = &faviconURL.String
	}
	if lastStatus.Valid {
		linkStats.LastStatus = &lastStatus.String
	}
	if lastCheckedAt.Valid {
		linkStats.LastCheckedAt = &lastCheckedAt.Time
	}
	linkStats.LastClickedAt = parseClickTimestamp(lastClickedAt)

	return &linkStats, nil
}

// Retrieves all links with their data
func (r *sqliteLinkRepository) GetAllLinksWithStats(ctx context.Context, userID int64, folderID *int64) ([]LinkWithStats, error) {
	query := `
		SELECT
			l.id, l.title, l.url, l.description, l.folder_id, l.custom_icon, l.favicon_url, l.created_at, l.updated_at,
			l.last_status, l.last_checked_at,
			COUNT(lc.id) as click_count,
			MAX(lc.clicked_at) as clicks_last_at
		FROM links l
		LEFT JOIN link_clicks lc ON l.id = lc.link_id
		WHERE l.user_id = ?
	`
	args := []any{userID}

	if folderID != nil {
		query += ` AND l.folder_id = ?`
		args = append(args, *folderID)
	}

	query += `
		GROUP BY l.id
		ORDER BY l.position ASC, l.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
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
		var lastStatus sql.NullString
		var lastCheckedAt sql.NullTime

		err := rows.Scan(
			&linkStats.ID,
			&linkStats.Title,
			&linkStats.URL,
			&description,
			&folderIDNull,
			&customIcon,
			&faviconURL,
			&linkStats.CreatedAt,
			&linkStats.UpdatedAt,
			&lastStatus,
			&lastCheckedAt,
			&linkStats.ClickCount,
			&lastClickedAt,
		)
		if err != nil {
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
		if lastStatus.Valid {
			linkStats.LastStatus = &lastStatus.String
		}
		if lastCheckedAt.Valid {
			linkStats.LastCheckedAt = &lastCheckedAt.Time
		}
		linkStats.LastClickedAt = parseClickTimestamp(lastClickedAt)

		links = append(links, linkStats)
	}

	return links, rows.Err()
}

// Reorder assigns positions 0..n-1 following orderedIDs and moves every link
// into the destination container. The client always sends the full ordered
// list of the container, so ids must be owned to be accepted.
func (r *sqliteLinkRepository) Reorder(ctx context.Context, userID int64, folderID *int64, orderedIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id FROM links WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	owned := make(map[int64]struct{})
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		owned[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, linkID := range orderedIDs {
		if _, ok := owned[linkID]; !ok {
			return ErrUnknownIDs
		}
	}

	query := `UPDATE links SET position = ?, folder_id = ? WHERE id = ? AND user_id = ?`
	for i, linkID := range orderedIDs {
		if _, err := tx.ExecContext(ctx, query, i, folderID, linkID, userID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// BulkMove lands the whole batch on top of the destination container,
// mirroring the single-link move: the block takes the range right below
// the container's current lowest position (or 0..n-1 when the container is
// empty), first id of the slice ends up topmost. Links already sitting in
// the destination are skipped and not counted.
func (r *sqliteLinkRepository) BulkMove(ctx context.Context, userID int64, ids []int64, folderID *int64) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var minPos sql.NullInt64
	if folderID != nil {
		q := `SELECT MIN(position) FROM links WHERE user_id = ? AND folder_id = ?`
		if err := tx.QueryRowContext(ctx, q, userID, *folderID).Scan(&minPos); err != nil {
			return 0, err
		}
	} else {
		q := `SELECT MIN(position) FROM links WHERE user_id = ? AND folder_id IS NULL`
		if err := tx.QueryRowContext(ctx, q, userID).Scan(&minPos); err != nil {
			return 0, err
		}
	}

	start := 0
	if minPos.Valid {
		start = int(minPos.Int64) - len(ids)
	}

	query := `
		UPDATE links
		SET folder_id = ?, position = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ? AND folder_id IS NOT ?
	`

	var moved int64
	for i, linkID := range ids {
		res, err := tx.ExecContext(ctx, query, folderID, start+i, linkID, userID, folderID)
		if err != nil {
			return 0, err
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		moved += rows
	}

	return moved, tx.Commit()
}

// BulkDelete removes all matching links in one transaction; clicks are
// cleaned up by the link_clicks cascade.
func (r *sqliteLinkRepository) BulkDelete(ctx context.Context, userID int64, ids []int64) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var deleted int64
	for _, linkID := range ids {
		res, err := tx.ExecContext(ctx,
			`DELETE FROM links WHERE id = ? AND user_id = ?`, linkID, userID,
		)
		if err != nil {
			return 0, err
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		deleted += rows
	}

	return deleted, tx.Commit()
}
