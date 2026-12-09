package repositories

import (
	"context"
	"database/sql"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    string
}

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	Count(ctx context.Context) (int64, error)
	UpdatePasswordByID(ctx context.Context, id int64, passwordHash string) error
	FindWallpaper(ctx context.Context, userID int64) (*Wallpaper, error)
	SetWallpaper(ctx context.Context, userID int64, wallpaper *Wallpaper) error
	ClearWallpaper(ctx context.Context, userID int64) error
}

// Account wallpaper metadata: relative path on disk (nil when unset) and
// the timestamp used as ETag for browser-side revalidation.
type Wallpaper struct {
	Path      string
	UpdatedAt string
}

type sqliteUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &sqliteUserRepository{db: db}
}

func (r *sqliteUserRepository) Create(ctx context.Context, email, passwordHash string) error {
	query := `
		INSERT INTO users(email, password_hash)
		VALUES (?, ?)
	`

	_, err := r.db.ExecContext(ctx, query, email, passwordHash)
	return err

}

func (r *sqliteUserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = ?
	`

	row := r.db.QueryRowContext(ctx, query, email)

	var user User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *sqliteUserRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE id = ?
	`

	row := r.db.QueryRowContext(ctx, query, id)

	var user User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *sqliteUserRepository) Count(ctx context.Context) (int64, error) {
	query := `
		SELECT COUNT(*) FROM users	
	`
	row := r.db.QueryRowContext(ctx, query)
	var c int64
	if err := row.Scan(&c); err != nil {
		return 0, err
	}
	return c, nil
}

func (r *sqliteUserRepository) UpdatePasswordByID(ctx context.Context, id int64, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query, passwordHash, id)
	return err
}

func (r *sqliteUserRepository) FindWallpaper(ctx context.Context, userID int64) (*Wallpaper, error) {
	query := `
		SELECT wallpaper_path, wallpaper_updated_at
		FROM users
		WHERE id = ?
	`

	// Both columns are NULL when no wallpaper is set
	var path, updatedAt sql.NullString
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&path, &updatedAt)
	if err != nil {
		return nil, err
	}
	if !path.Valid || path.String == "" {
		return nil, sql.ErrNoRows
	}

	return &Wallpaper{Path: path.String, UpdatedAt: updatedAt.String}, nil
}

func (r *sqliteUserRepository) SetWallpaper(ctx context.Context, userID int64, wallpaper *Wallpaper) error {
	query := `
		UPDATE users
		SET wallpaper_path = ?, wallpaper_updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query, wallpaper.Path, wallpaper.UpdatedAt, userID)
	return err
}

func (r *sqliteUserRepository) ClearWallpaper(ctx context.Context, userID int64) error {
	query := `
		UPDATE users
		SET wallpaper_path = NULL, wallpaper_updated_at = NULL
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}
