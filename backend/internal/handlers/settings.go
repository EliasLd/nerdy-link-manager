package handlers

import (
	"errors"
	"io"
	"net/http"

	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
	"github.com/EliasLd/nerdy-link-manager/internal/services"
)

type SettingsHandler struct {
	service *services.SettingsService
}

func NewSettingsHandler(service *services.SettingsService) *SettingsHandler {
	return &SettingsHandler{service: service}
}

// GetAll answers GET /api/settings with the user's stored settings map.
func (h *SettingsHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	settings, err := h.service.GetAll(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to read settings"})
		return
	}

	respondJSON(w, http.StatusOK, settings)
}

// Set answers PUT /api/settings/{key} by replacing the stored value of one
// setting with the request body.
func (h *SettingsHandler) Set(w http.ResponseWriter, r *http.Request, key string) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, services.MaxSettingBytes)
	value, err := io.ReadAll(r.Body)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	if err := h.service.Set(r.Context(), userID, key, value); err != nil {
		switch {
		case errors.Is(err, services.ErrUnknownSetting):
			respondJSON(w, http.StatusNotFound, ErrorResponse{Error: "unknown setting key"})
		case errors.Is(err, services.ErrInvalidSetting):
			respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "setting value must be a small JSON object"})
		default:
			respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to save setting"})
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
