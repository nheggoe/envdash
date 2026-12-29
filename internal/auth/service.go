package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"envdash/internal/util"
)

var (
	ErrFailedToGenerate = errors.New("failed to generate api key")
	ErrInvalidKey       = errors.New("invalid API key")
)

// Service creates, checks, and revokes API keys.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (svc *Service) Authenticate(ctx context.Context, apiKey string) error {
	exists, err := svc.repo.Exists(ctx, apiKey)
	if err != nil {
		return err
	}
	if !exists {
		return ErrInvalidKey
	}
	return nil
}

// NewAPIKey generates a new API key, stores it in the repository, and returns it or an error if the operation fails.
func (svc *Service) NewAPIKey(ctx context.Context, entry Entry) (string, error) {
	if err := entry.Validate(); err != nil {
		return "", err
	}
	apiKey, err := generateAPIKey()
	if err != nil {
		return "", ErrFailedToGenerate
	}

	ts := time.Now()
	entry.ApiKey = apiKey
	entry.CreatedAt = util.FormatTime(ts)

	if err := svc.repo.Create(ctx, apiKey, entry); err != nil {
		return "", fmt.Errorf("failed to persist auth entry: %w", err)
	}
	return apiKey, nil
}

// RevokeAPIKey deletes the specified API key from the repository and returns an error if the operation is unsuccessful.
func (svc *Service) RevokeAPIKey(ctx context.Context, apiKey string) error {
	if err := svc.repo.Delete(ctx, apiKey); err != nil {
		return fmt.Errorf("failed to delete api key: %w", err)
	}
	return nil
}

// generateAPIKey generates a new API key prefixed with "sk-envdash-" and
// returns it as a string, or an error if generation fails.
func generateAPIKey() (string, error) {
	b := make([]byte, 16) //nolint:mnd
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "sk-envdash-" + hex.EncodeToString(b), nil
}
