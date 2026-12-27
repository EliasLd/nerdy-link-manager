package services

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
)

var (
	ErrNoWallpaper  = errors.New("no wallpaper set")
	ErrInvalidImage = errors.New("image must be a png, jpeg or webp")
)

// Only these image types are accepted; the real type is detected from the
// file bytes, never from the client-provided filename.
var wallpaperExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

// ContentTypeFromPath returns the mime type for a stored wallpaper filename.
func ContentTypeFromPath(path string) string {
	switch filepath.Ext(path) {
	case ".png":
		return "image/png"
	case ".jpg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

type WallpaperService struct {
	repo repositories.UserRepository
	dir  string // directory holding the wallpaper files
}

// NewWallpaperService stores wallpapers under <dataDir>/wallpapers.
func NewWallpaperService(repo repositories.UserRepository, dataDir string) *WallpaperService {
	return &WallpaperService{
		repo: repo,
		dir:  filepath.Join(dataDir, "wallpapers"),
	}
}

// filename resolves a stored wallpaper path inside the wallpaper directory.
// The value is server-generated ("<uid>.<ext>"), and Base keeps even a
// tampered row from escaping the directory.
func (s *WallpaperService) filename(name string) string {
	return filepath.Join(s.dir, filepath.Base(name))
}

// Get returns the stored wallpaper metadata and opens its file.
func (s *WallpaperService) Get(ctx context.Context, userID int64) (*repositories.Wallpaper, *os.File, error) {
	wallpaper, err := s.repo.FindWallpaper(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrNoWallpaper
		}
		return nil, nil, err
	}

	file, err := os.Open(s.filename(wallpaper.Path))
	if err != nil {
		// The database points to a file that no longer exists on disk
		return nil, nil, ErrNoWallpaper
	}

	return wallpaper, file, nil
}

// Store detects the real image type, atomically replaces the file on disk
// and records it for the user. Returns the new timestamp used as ETag.
func (s *WallpaperService) Store(ctx context.Context, userID int64, uploaded multipart.File) (string, error) {
	// Read the first bytes to sniff the type, then keep the rest of the
	// stream so a single copy writes the whole upload
	head := make([]byte, 512)
	n, err := io.ReadFull(uploaded, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", fmt.Errorf("failed to read upload: %w", err)
	}

	contentType := http.DetectContentType(head[:n])
	extension, ok := wallpaperExtensions[contentType]
	if !ok {
		return "", ErrInvalidImage
	}

	newFilename := fmt.Sprintf("%d%s", userID, extension)
	newPath := filepath.Join(s.dir, newFilename)

	// The database stores the filename relative to the wallpaper directory
	// so moving DATA_DIR does not invalidate existing records
	previous, prevErr := s.repo.FindWallpaper(ctx, userID)

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create wallpaper directory: %w", err)
	}

	temp, err := os.CreateTemp(s.dir, ".wallpaper-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %w", err)
	}
	tempPath := temp.Name()

	// Write, then rename on the same filesystem for an atomic swap
	if _, err := io.Copy(temp, io.MultiReader(bytes.NewReader(head[:n]), uploaded)); err != nil {
		temp.Close()
		os.Remove(tempPath)
		return "", fmt.Errorf("failed to write wallpaper: %w", err)
	}
	if err := temp.Close(); err != nil {
		os.Remove(tempPath)
		return "", fmt.Errorf("failed to write wallpaper: %w", err)
	}
	if err := os.Rename(tempPath, newPath); err != nil {
		os.Remove(tempPath)
		return "", fmt.Errorf("failed to move wallpaper into place: %w", err)
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
	record := &repositories.Wallpaper{Path: newFilename, UpdatedAt: updatedAt}
	if err := s.repo.SetWallpaper(ctx, userID, record); err != nil {
		// When the rename replaced the previous wallpaper (same name), the
		// old bytes are gone either way: keep the new file so the still
		// valid record has something to serve instead of dangling
		if prevErr != nil || previous.Path != newFilename {
			os.Remove(newPath)
		}
		return "", fmt.Errorf("failed to record wallpaper: %w", err)
	}

	// Cleanup of a previous upload only after the new one is fully in place
	if prevErr == nil && previous.Path != newFilename {
		os.Remove(s.filename(previous.Path))
	}

	return updatedAt, nil
}

// Delete removes the stored file and clears the user's record. Missing
// wallpaper or file is fine: the deletion is idempotent.
func (s *WallpaperService) Delete(ctx context.Context, userID int64) error {
	wallpaper, err := s.repo.FindWallpaper(ctx, userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("failed to look up wallpaper: %w", err)
	}

	if err := s.repo.ClearWallpaper(ctx, userID); err != nil {
		return fmt.Errorf("failed to clear wallpaper: %w", err)
	}

	if err == nil && wallpaper.Path != "" {
		os.Remove(s.filename(wallpaper.Path))
	}

	return nil
}
