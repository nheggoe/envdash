package repo

import (
	"context"
	"envdash/internal/model"
)

type AuthenticationRepo interface {
	Create(ctx context.Context, apiKey string, entry model.AuthEntry) error
	Delete(ctx context.Context, apiKey string) error
	Exists(ctx context.Context, apiKey string) (bool, error)
}
