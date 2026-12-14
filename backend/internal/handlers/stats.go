package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/EliasLd/nerdy-link-manager/internal/middleware"
	"github.com/EliasLd/nerdy-link-manager/internal/services"
)

type StatsHandler struct {
	service *services.StatsService
}

func NewStatsHandler(service *services.StatsService) *StatsHandler {
	return &StatsHandler{service: service}
}

const (
	defaultStatsDays = 30
	maxStatsDays     = 365
)

// GET /api/stats?days=N
func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	days := defaultStatsDays
	rawDays := strings.TrimSpace(r.URL.Query().Get("days"))
	if rawDays != "" {
		parsed, err := strconv.Atoi(rawDays)
		if err != nil || parsed < 1 {
			respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid days"})
			return
		}
		if parsed > maxStatsDays {
			parsed = maxStatsDays
		}
		days = parsed
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	summary, err := h.service.GetSummary(r.Context(), userID, days)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to fetch stats"})
		return
	}

	respondJSON(w, http.StatusOK, summary)
}
