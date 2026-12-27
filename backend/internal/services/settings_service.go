package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/EliasLd/nerdy-link-manager/internal/repositories"
)

// Only keys the backend accepts; new account-synced preferences join this
// list. A stored value is an opaque JSON object of string properties:
// action and combo validation stay frontend-side, so the frontend registry
// can scale without edits here.
var allowedSettingKeys = map[string]struct{}{
	"shortcuts": {},
}

const MaxSettingBytes = 4 << 10 // 4 KB

var (
	ErrUnknownSetting = errors.New("unknown setting key")
	ErrInvalidSetting = errors.New("invalid setting value")
)

type SettingsService struct {
	repo repositories.SettingsRepository
}

func NewSettingsService(repo repositories.SettingsRepository) *SettingsService {
	return &SettingsService{repo: repo}
}

func (s *SettingsService) GetAll(ctx context.Context, userID int64) (map[string]string, error) {
	return s.repo.GetAll(ctx, userID)
}

// Set validates one setting against the key allowlist and the value shape,
// storing a compacted serialization so reads are deterministic.
func (s *SettingsService) Set(ctx context.Context, userID int64, key string, value []byte) error {
	if _, ok := allowedSettingKeys[key]; !ok {
		return ErrUnknownSetting
	}
	if len(value) > MaxSettingBytes {
		return ErrInvalidSetting
	}

	var payload map[string]string
	// Unmarshal instead of a decoder: it rejects trailing data after the
	// object, so only one clean JSON value is ever stored
	if err := json.Unmarshal(value, &payload); err != nil {
		return ErrInvalidSetting
	}

	compact, err := json.Marshal(payload)
	if err != nil {
		return ErrInvalidSetting
	}

	return s.repo.Set(ctx, userID, key, string(compact))
}
