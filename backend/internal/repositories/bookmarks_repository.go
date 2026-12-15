package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/bookmarks"
)

// ImportCounts reports what an import produced, so the UI can tell the user
// what happened (imported / skipped / new and reused folders).
type ImportCounts struct {
	LinksImported  int64 `json:"links_imported"`
	LinksSkipped   int64 `json:"links_skipped"`
	FoldersCreated int64 `json:"folders_created"`
	FoldersReused  int64 `json:"folders_reused"`
}

// BookmarkFolder is an export-only folder view; it carries the position the
// regular Folder model does not expose.
type BookmarkFolder struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Position int64  `json:"position"`
}

// BookmarkLink is an export-only link view: every stored field plus position
// and click count, so the JSON archive is full fidelity.
type BookmarkLink struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Description *string   `json:"description,omitempty"`
	FolderID    *int64    `json:"folder_id,omitempty"`
	CustomIcon  *string   `json:"custom_icon,omitempty"`
	FaviconURL  *string   `json:"favicon_url,omitempty"`
	Position    int64     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ClickCount  int64     `json:"click_count"`
}

// BookmarksSnapshot is the user's full bookmarks state in display order.
type BookmarksSnapshot struct {
	Folders []BookmarkFolder `json:"folders"`
	Links   []BookmarkLink   `json:"links"`
}

type BookmarksRepository interface {
	// Import merges a flattened bookmarks plan in one transaction: all of it
	// or nothing.
	Import(ctx context.Context, userID int64, plan *bookmarks.Plan) (ImportCounts, error)

	// ExportSnapshot reads everything the exports render, in display order.
	ExportSnapshot(ctx context.Context, userID int64) (*BookmarksSnapshot, error)
}

type sqliteBookmarksRepository struct {
	db *sql.DB
}

func NewBookmarksRepository(db *sql.DB) BookmarksRepository {
	return &sqliteBookmarksRepository{db: db}
}

// Timestamp format matches the CURRENT_TIMESTAMP storage of the links and
// folders tables, keeping created_at a plain DATETIME value.
const sqliteTimestamp = "2006-01-02 15:04:05"

// normalizeBookmarkURL makes duplicate detection resilient to the trivial
// spelling differences exports carry: trimmed, trailing slash dropped and
// scheme with host lowercased, while path, query and fragment keep their case.
func normalizeBookmarkURL(raw string) string {
	u := strings.TrimSuffix(strings.TrimSpace(raw), "/")

	scheme, rest, ok := strings.Cut(u, "://")
	if !ok || scheme == "" || strings.ContainsAny(scheme, "/?#") {
		return u
	}
	host := rest
	if cut := strings.IndexAny(rest, "/?#"); cut >= 0 {
		host = rest[:cut]
	}
	return strings.ToLower(scheme) + "://" + strings.ToLower(host) + rest[len(host):]
}

// Import applies a bookmarks plan: folders reuse their existing name (the
// schema guarantees unique folder names per user), links whose URL the user
// already owns are skipped, everything else appends to the end of its
// container so the file's document order is preserved.
func (r *sqliteBookmarksRepository) Import(ctx context.Context, userID int64, plan *bookmarks.Plan) (ImportCounts, error) {
	counts := ImportCounts{}
	if plan == nil {
		return counts, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return counts, err
	}
	defer tx.Rollback()

	// Folders: reuse by name, create and append the missing ones
	folderIDs := make(map[string]int64, len(plan.FolderNames))
	for _, name := range plan.FolderNames {
		var existing sql.NullInt64
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM folders WHERE user_id = ? AND name = ?`, userID, name,
		).Scan(&existing)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return counts, err
		}

		if existing.Valid {
			folderIDs[name] = existing.Int64
			counts.FoldersReused++
			continue
		}

		var maxPos sql.NullInt64
		if err := tx.QueryRowContext(ctx,
			`SELECT MAX(position) FROM folders WHERE user_id = ?`, userID,
		).Scan(&maxPos); err != nil {
			return counts, err
		}
		position := int64(0)
		if maxPos.Valid {
			position = maxPos.Int64 + 1
		}

		result, err := tx.ExecContext(ctx,
			`INSERT INTO folders(user_id, name, position) VALUES (?, ?, ?)`, userID, name, position,
		)
		if err != nil {
			return counts, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return counts, err
		}

		folderIDs[name] = id
		counts.FoldersCreated++
	}

	// Links: the skip set starts as everything the user already owns
	known := make(map[string]struct{})
	rows, err := tx.QueryContext(ctx, `SELECT url FROM links WHERE user_id = ?`, userID)
	if err != nil {
		return counts, err
	}
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			rows.Close()
			return counts, err
		}
		known[normalizeBookmarkURL(url)] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return counts, err
	}
	rows.Close()

	// Positions continue at the end of each container; one MAX query per
	// container, then carried in memory. -1 keys the loose container.
	const looseKey = int64(-1)
	nextPos := make(map[int64]int64, len(folderIDs)+1)
	position := func(folderID int64) (int64, error) {
		if pos, ok := nextPos[folderID]; ok {
			return pos, nil
		}

		query := `SELECT MAX(position) FROM links WHERE user_id = ? AND folder_id IS NULL`
		args := []any{userID}
		if folderID != looseKey {
			query = `SELECT MAX(position) FROM links WHERE user_id = ? AND folder_id = ?`
			args = append(args, folderID)
		}

		var maxPos sql.NullInt64
		if err := tx.QueryRowContext(ctx, query, args...).Scan(&maxPos); err != nil {
			return 0, err
		}
		if !maxPos.Valid {
			return 0, nil
		}
		return maxPos.Int64 + 1, nil
	}

	loose := looseKey
	for _, link := range plan.Links {
		key := loose
		var folderID any
		if link.Folder != "" {
			id, ok := folderIDs[link.Folder]
			if !ok {
				return counts, fmt.Errorf("import plan references unknown folder %q", link.Folder)
			}
			key = id
			folderID = id
		}

		normalized := normalizeBookmarkURL(link.URL)
		if _, dup := known[normalized]; dup {
			counts.LinksSkipped++
			continue
		}

		pos, err := position(key)
		if err != nil {
			return counts, err
		}

		stamp := time.Now().UTC().Format(sqliteTimestamp)
		if link.AddDate != nil {
			stamp = link.AddDate.UTC().Format(sqliteTimestamp)
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO links(title, url, description, user_id, folder_id, custom_icon, favicon_url, position, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, NULL, NULL, ?, ?, ?)
		`, link.Title, link.URL, userID, folderID, pos, stamp, stamp); err != nil {
			return counts, err
		}

		known[normalized] = struct{}{}
		nextPos[key] = pos + 1
		counts.LinksImported++
	}

	return counts, tx.Commit()
}

// ExportSnapshot reads the user's folders and links in display order
// (position ASC, newest first within a position), links joined with their
// click counts for archive fidelity.
func (r *sqliteBookmarksRepository) ExportSnapshot(ctx context.Context, userID int64) (*BookmarksSnapshot, error) {
	snapshot := &BookmarksSnapshot{
		Folders: []BookmarkFolder{},
		Links:   []BookmarkLink{},
	}

	folderRows, err := r.db.QueryContext(ctx, `
		SELECT id, name, position
		FROM folders
		WHERE user_id = ?
		ORDER BY position ASC, created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer folderRows.Close()

	for folderRows.Next() {
		var folder BookmarkFolder
		if err := folderRows.Scan(&folder.ID, &folder.Name, &folder.Position); err != nil {
			return nil, err
		}
		snapshot.Folders = append(snapshot.Folders, folder)
	}
	if err := folderRows.Err(); err != nil {
		return nil, err
	}
	folderRows.Close()

	linkRows, err := r.db.QueryContext(ctx, `
		SELECT
			l.id, l.title, l.url, l.description, l.folder_id, l.custom_icon, l.favicon_url, l.position, l.created_at, l.updated_at,
			COUNT(lc.id) as click_count
		FROM links l
		LEFT JOIN link_clicks lc ON l.id = lc.link_id
		WHERE l.user_id = ?
		GROUP BY l.id
		ORDER BY l.position ASC, l.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer linkRows.Close()

	for linkRows.Next() {
		var link BookmarkLink
		var description, customIcon, faviconURL sql.NullString
		var folderID sql.NullInt64

		if err := linkRows.Scan(
			&link.ID,
			&link.Title,
			&link.URL,
			&description,
			&folderID,
			&customIcon,
			&faviconURL,
			&link.Position,
			&link.CreatedAt,
			&link.UpdatedAt,
			&link.ClickCount,
		); err != nil {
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

		snapshot.Links = append(snapshot.Links, link)
	}

	return snapshot, linkRows.Err()
}
