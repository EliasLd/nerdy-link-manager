package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
	"github.com/EliasLd/nerdy-link-manager/internal/services"
)

// Same headroom class as the wallpaper upload: real browser exports land in
// the low megabytes, the limit only guards pathological uploads.
const maxBookmarksBytes = 5 << 20 // 5 MB

type BookmarksHandler struct {
	service *services.BookmarksService
}

func NewBookmarksHandler(service *services.BookmarksService) *BookmarksHandler {
	return &BookmarksHandler{service: service}
}

// POST /api/links/import — multipart form with a "file" field holding a
// Netscape bookmarks.html export.
func (h *BookmarksHandler) Import(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBookmarksBytes)

	file, _, err := r.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			respondJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "file too large (max 5 MB)"})
			return
		}
		respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "multipart form with a file field is required"})
		return
	}
	defer file.Close()

	counts, err := h.service.Import(r.Context(), userID, file)
	if err != nil {
		if errors.Is(err, services.ErrInvalidBookmarks) {
			respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "unrecognized bookmarks file"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to import bookmarks"})
		return
	}

	respondJSON(w, http.StatusOK, counts)
}

// GET /api/export/bookmarks.html
func (h *BookmarksHandler) ExportHTML(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	data, err := h.service.ExportHTML(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to export bookmarks"})
		return
	}

	stamp := time.Now().UTC().Format("20060102")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "bookmarks-"+stamp+".html"))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// GET /api/export/bookmarks.json
func (h *BookmarksHandler) ExportJSON(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	data, err := h.service.ExportJSON(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to export bookmarks"})
		return
	}

	stamp := time.Now().UTC().Format("20060102")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "nlm-archive-"+stamp+".json"))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
