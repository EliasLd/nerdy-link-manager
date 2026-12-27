package repositories

import (
	"context"
	"database/sql"
	"time"
)

type Folder struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FolderRepository interface {
	Create(ctx context.Context, userID int64, name string) (*Folder, error)
	FindByID(ctx context.Context, userID, folderID int64) (*Folder, error)
	FindAll(ctx context.Context, userID int64) ([]Folder, error)
	Update(ctx context.Context, userID, folderID int64, name string) (*Folder, error)
	Delete(ctx context.Context, userID, folderID int64) error

	// Reorder assigns positions 0..n-1 following orderedIDs.
	Reorder(ctx context.Context, userID int64, orderedIDs []int64) error
}

// nextFolderPosition computes the position of a folder added on top of the
// user's folder order: one below the current minimum, or 0 when empty.
func nextFolderPosition(ctx context.Context, runner dbRunner, userID int64) (int64, error) {
	var minPos sql.NullInt64
	if err := runner.QueryRowContext(ctx, `SELECT MIN(position) FROM folders WHERE user_id = ?`, userID).Scan(&minPos); err != nil {
		return 0, err
	}
	if !minPos.Valid {
		return 0, nil
	}
	return minPos.Int64 - 1, nil
}

type sqliteFolderRepository struct {
	db *sql.DB
}

func NewFolderRepository(db *sql.DB) FolderRepository {
	return &sqliteFolderRepository{db: db}
}

func (r *sqliteFolderRepository) Create(ctx context.Context, userID int64, name string) (*Folder, error) {
	q := `INSERT INTO folders(user_id, name, position) VALUES (?, ?, ?)`

	// New folders land on top of the folder order; the position read and
	// the insert share one transaction like the link equivalent
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	position, err := nextFolderPosition(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx, q, userID, name, position)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.FindByID(ctx, userID, id)
}

func (r *sqliteFolderRepository) FindByID(ctx context.Context, userID, folderID int64) (*Folder, error) {
	q := `
		SELECT id, user_id, name, created_at, updated_at
		FROM folders
		WHERE id = ? AND user_id = ?
	`
	row := r.db.QueryRowContext(ctx, q, folderID, userID)

	var f Folder
	if err := row.Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *sqliteFolderRepository) FindAll(ctx context.Context, userID int64) ([]Folder, error) {
	q := `
		SELECT id, user_id, name, created_at, updated_at
		FROM folders
		WHERE user_id = ?
		ORDER BY position ASC, created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Folder{}
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *sqliteFolderRepository) Update(ctx context.Context, userID, folderID int64, name string) (*Folder, error) {
	q := `
		UPDATE folders
		SET name = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
	`
	res, err := r.db.ExecContext(ctx, q, name, folderID, userID)
	if err != nil {
		return nil, err
	}
	ra, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if ra == 0 {
		return nil, sql.ErrNoRows
	}
	return r.FindByID(ctx, userID, folderID)
}

func (r *sqliteFolderRepository) Delete(ctx context.Context, userID, folderID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// The folder's links (latest first) move to the end of the loose
	// sequence instead of keeping positions colliding with it
	movedRows, err := tx.QueryContext(ctx, `
		SELECT id FROM links
		WHERE user_id = ? AND folder_id = ?
		ORDER BY created_at DESC, id DESC
	`, userID, folderID)
	if err != nil {
		return err
	}
	var movedIDs []int64
	for movedRows.Next() {
		var id int64
		if err := movedRows.Scan(&id); err != nil {
			movedRows.Close()
			return err
		}
		movedIDs = append(movedIDs, id)
	}
	if err := movedRows.Err(); err != nil {
		movedRows.Close()
		return err
	}
	movedRows.Close()

	// Existing loose links keep their relative order
	looseRows, err := tx.QueryContext(ctx, `
		SELECT id FROM links
		WHERE user_id = ? AND folder_id IS NULL
		ORDER BY position ASC, created_at DESC, id DESC
	`, userID)
	if err != nil {
		return err
	}
	var looseIDs []int64
	for looseRows.Next() {
		var id int64
		if err := looseRows.Scan(&id); err != nil {
			looseRows.Close()
			return err
		}
		looseIDs = append(looseIDs, id)
	}
	if err := looseRows.Err(); err != nil {
		looseRows.Close()
		return err
	}
	looseRows.Close()

	// 1) unlink links
	if _, err := tx.ExecContext(ctx, `
		UPDATE links
		SET folder_id = NULL
		WHERE folder_id = ? AND user_id = ?
	`, folderID, userID); err != nil {
		return err
	}

	// 2) delete folder
	res, err := tx.ExecContext(ctx, `DELETE FROM folders WHERE id = ? AND user_id = ?`, folderID, userID)
	if err != nil {
		return err
	}
	ra, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if ra == 0 {
		return sql.ErrNoRows
	}

	// 3) reindex the full loose sequence
	for i, id := range append(looseIDs, movedIDs...) {
		if _, err := tx.ExecContext(ctx, `UPDATE links SET position = ? WHERE id = ? AND user_id = ?`, i, id, userID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Reorder assigns positions 0..n-1 following orderedIDs.
func (r *sqliteFolderRepository) Reorder(ctx context.Context, userID int64, orderedIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id FROM folders WHERE user_id = ?`, userID)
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

	for _, folderID := range orderedIDs {
		if _, ok := owned[folderID]; !ok {
			return ErrUnknownIDs
		}
	}

	for i, folderID := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE folders SET position = ? WHERE id = ? AND user_id = ?`, i, folderID, userID); err != nil {
			return err
		}
	}

	return tx.Commit()
}
