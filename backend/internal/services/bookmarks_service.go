package services

import (
	"context"
	"errors"
	"io"

	"github.com/EliasLd/nerdy-link-manager/internal/bookmarks"
	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
)

// ErrInvalidBookmarks reports an uploaded file that is not a bookmarks
// export.
var ErrInvalidBookmarks = errors.New("unrecognized bookmarks file")

type BookmarksService struct {
	repo repositories.BookmarksRepository
}

func NewBookmarksService(repo repositories.BookmarksRepository) *BookmarksService {
	return &BookmarksService{repo: repo}
}

// Import parses a Netscape bookmarks.html file and merges it into the
// user's data: folders flatten by name (the app model has no nesting) and
// existing URLs are skipped, not duplicated.
func (s *BookmarksService) Import(ctx context.Context, userID int64, file io.Reader) (repositories.ImportCounts, error) {
	root, err := bookmarks.Parse(file)
	if err != nil {
		return repositories.ImportCounts{}, ErrInvalidBookmarks
	}

	return s.repo.Import(ctx, userID, bookmarks.Flatten(root))
}
