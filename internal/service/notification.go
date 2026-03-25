package service

import (
	"context"
	"envdash/internal/model"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrMissingURL           = errors.New("url is required")
	ErrMissingEvent         = errors.New("event is required")
)

// Notifier is the interface for firing webhook events.
// Any service that needs to trigger notifications depends on this.
type Notifier interface {
	Notify(ctx context.Context, event model.Event, country string)
}

// NotificationRepo defines the persistence contract for notifications.
type NotificationRepo interface {
	Create(ctx context.Context, notification model.Notification) (string, error)
	Get(ctx context.Context, id string) (model.Notification, error)
	GetAll(ctx context.Context) ([]model.Notification, error)
	GetByEvent(ctx context.Context, event string) ([]model.Notification, error)
	Delete(ctx context.Context, id string) error
	CountWebhooks(ctx context.Context) (int, error)
}

// NotificationService defines the business logic for managing webhooks.
type NotificationService interface {
	Notifier
	Create(ctx context.Context, notification model.Notification) (string, error)
	GetByID(ctx context.Context, id string) (model.Notification, error)
	GetAll(ctx context.Context) ([]model.Notification, error)
	Delete(ctx context.Context, id string) error
	CountWebhooks(ctx context.Context) (int, error)
}

// NotificationImpl implements NotificationService.
type NotificationImpl struct {
	repo NotificationRepo
}

// NewNotificationService initializes a NotificationService with the provided repo.
func NewNotificationService(repo NotificationRepo) NotificationService {
	return &NotificationImpl{repo: repo}
}

// Notify dispatches webhook POSTs to all registered listeners matching the event and country.
func (s *NotificationImpl) Notify(ctx context.Context, event model.Event, country string) {
	notes, err := s.repo.GetByEvent(ctx, string(event))
	if err != nil {
		slog.Error("failed to get notifications", "event", event, "error", err)
		return
	}

	for _, n := range notes {
		if n.Country != "" && n.Country != country {
			continue
		}
		go func(webhookID, url string) {
			// #nosec G107 - The URL comes from our own Firestore database and is controlled.
			resp, err := http.Post(url, "application/json", nil)
			if err != nil {
				slog.Error("webhook dispatch failed", "id", webhookID, "url", url, "error", err)
				return
			}
			defer resp.Body.Close()
		}(n.ID, n.URL)
	}
}

// Create validates and stores a new webhook registration.
func (s *NotificationImpl) Create(ctx context.Context, notification model.Notification) (string, error) {
	if notification.URL == "" {
		return "", ErrMissingURL
	}
	if notification.Event == "" {
		return "", ErrMissingEvent
	}

	id, err := s.repo.Create(ctx, notification)
	if err != nil {
		return "", fmt.Errorf("create notification: %w", err)
	}
	return id, nil
}

// GetByID retrieves a notification by its ID.
func (s *NotificationImpl) GetByID(ctx context.Context, id string) (model.Notification, error) {
	n, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Notification{}, fmt.Errorf("%w %q: %v", ErrNotificationNotFound, id, err)
	}
	return n, nil
}

// GetAll retrieves all notification registrations.
func (s *NotificationImpl) GetAll(ctx context.Context) ([]model.Notification, error) {
	notes, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all notifications: %w", err)
	}
	return notes, nil
}

// Delete removes a notification registration.
func (s *NotificationImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("%w %q: %v", ErrNotificationNotFound, id, err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (s *NotificationImpl) CountWebhooks(ctx context.Context) (int, error) {
	return s.repo.CountWebhooks(ctx)
}

// noopNotifier is used when no notification service is available.
var _ Notifier = (*noopNotifier)(nil)

type noopNotifier struct{}

func (n *noopNotifier) Notify(context.Context, model.Event, string) {}

// NoopNotifier returns a Notifier that does nothing. Useful for testing.
func NoopNotifier() Notifier {
	return &noopNotifier{}
}
