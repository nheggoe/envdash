package repo

import (
	"context"
	"envdash/internal/model"
)

// RegistrationRepo defines the persistence contract for registrations.
type RegistrationRepo interface {
	Create(ctx context.Context, reg model.Registration) (string, error)
	Get(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Set(ctx context.Context, id string, reg model.Registration) error
	Update(ctx context.Context, id string, fields map[string]any) error
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
}
