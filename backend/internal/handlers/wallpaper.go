package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
	"github.com/EliasLd/nerdy-link-manager/internal/services"
)

const maxWallpaperBytes = 10 << 20 // 10 MB

type WallpaperHandler struct {
	service *services.WallpaperService
}

func NewWallpaperHandler(service *services.WallpaperService) *WallpaperHandler {
	return &WallpaperHandler{service: service}
}

// Put stores a multipart upload as the account wallpaper.
func (h *WallpaperHandler) Put(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxWallpaperBytes)

	uploaded, _, err := r.FormFile("image")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "image too large (max 10 MB)", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "multipart form with an image field is required", http.StatusBadRequest)
		return
	}
	defer uploaded.Close()

	updatedAt, err := h.service.Store(r.Context(), userID, uploaded)
	if err != nil {
		if errors.Is(err, services.ErrInvalidImage) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "could not save wallpaper", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"updated_at": updatedAt})
}

// Get serves the wallpaper bytes; the stored timestamp is the ETag so
// browsers can revalidate cheaply.
func (h *WallpaperHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	wallpaper, file, err := h.service.Get(r.Context(), userID)
	if err != nil {
		if errors.Is(err, services.ErrNoWallpaper) {
			http.Error(w, "no wallpaper set", http.StatusNotFound)
			return
		}
		http.Error(w, "could not read wallpaper", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// http.ServeContent answers If-None-Match revalidations with 304
	// as long as the ETag is set here
	w.Header().Set("Content-Type", services.ContentTypeFromPath(wallpaper.Path))
	w.Header().Set("Cache-Control", "private, must-revalidate")
	w.Header().Set("ETag", `"`+wallpaper.UpdatedAt+`"`)

	modtime, err := time.Parse(time.RFC3339Nano, wallpaper.UpdatedAt)
	if err != nil {
		if info, statErr := file.Stat(); statErr == nil {
			modtime = info.ModTime()
		}
	}

	http.ServeContent(w, r, wallpaper.Path, modtime, file)
}

// Delete clears the account wallpaper.
func (h *WallpaperHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.service.Delete(r.Context(), userID); err != nil {
		http.Error(w, "could not delete wallpaper", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
