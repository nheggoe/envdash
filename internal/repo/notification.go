package repo

import (
	"context"
	"envdash/internal/model"
)

// NotificationRepo defines the persistence contract for notifications.
type NotificationRepo interface {
	Create(ctx context.Context, notification model.Notification) (string, error)
	Get(ctx context.Context, id string) (model.Notification, error)
	GetAll(ctx context.Context) ([]model.Notification, error)
	GetByEvent(ctx context.Context, event model.Event) ([]model.Notification, error)
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
	CountWebhooks(ctx context.Context) (int, error)
}
