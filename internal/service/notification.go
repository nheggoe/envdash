package service

import (
	"bytes"
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/util"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultNotificationTimeout = 5 * time.Second

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrMissingURL           = errors.New("url is required")
	ErrMissingEvent         = errors.New("event is required")
	ErrBadURL               = errors.New("invalid url")
)

// Notifier is the interface for firing webhook events.
// Any service that needs to trigger notifications depends on this.
type Notifier interface {
	Notify(ctx context.Context, event model.Event, country string, timeStamp time.Time)
}

// NotificationRepo defines the persistence contract for notifications.
type NotificationRepo interface {
	Create(ctx context.Context, notification model.Notification) (string, error)
	Get(ctx context.Context, id string) (model.Notification, error)
	GetAll(ctx context.Context) ([]model.Notification, error)
	GetByEvent(ctx context.Context, event string) ([]model.Notification, error)
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
	CountWebhooks(ctx context.Context) (int, error)
}

// NotificationService defines the business logic for managing webhooks.
type NotificationService interface {
	// Notifier is the interface for firing webhook events.
	// Any service that needs to trigger notifications depends on this.
	Notifier
	// Create registers a new notification and returns its unique identifier or an error if the operation fails.
	Create(ctx context.Context, notification model.Notification) (string, error)
	// GetByID retrieves a notification by its unique identifier. Returns the notification or an error if not found.
	GetByID(ctx context.Context, id string) (model.Notification, error)
	// GetAll retrieves all registered notifications from the data source. Returns a slice of notifications or an error.
	GetAll(ctx context.Context) ([]model.Notification, error)
	// Delete removes a notification from the data source using its unique identifier. Returns an error if the operation fails.
	Delete(ctx context.Context, id string) error
	// DeleteMany removes multiple notifications atomically. If one id is invalid/missing, none are deleted.
	DeleteMany(ctx context.Context, ids []string) error
	// CountWebhooks returns the total number of registered webhooks or an error if the operation fails.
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
func (svc *NotificationImpl) Notify(ctx context.Context, event model.Event, countryISOCode string, timeStamp time.Time) {
	subscribers, err := svc.repo.GetByEvent(ctx, string(event))
	if err != nil {
		slog.Error("failed to fetch subscribers", "event", event, "error", err)
		return
	}

	ctx = context.WithoutCancel(ctx)

	for _, sub := range subscribers {
		if sub.CountryISOCode == "" || strings.EqualFold(sub.CountryISOCode, countryISOCode) {
			go postToSubscriber(ctx, sub, timeStamp)
		}
	}
}

type webhookPayload struct {
	ID      string      `json:"id"`
	Country string      `json:"country"`
	Event   model.Event `json:"event"`
	Time    string      `json:"time"`
	Details *struct {
		Field         string  `json:"field"`
		Operator      string  `json:"operator"`
		Threshold     float64 `json:"threshold"`
		MeasuredValue float64 `json:"measuredValue"`
	} `json:"details,omitempty"`
}

func toWebhookPayload(notification model.Notification, timeStamp time.Time) webhookPayload {
	return webhookPayload{
		ID:      notification.ID,
		Country: notification.CountryISOCode,
		Event:   notification.Event,
		Time:    util.FormatTime(timeStamp),
	}
}

func postToSubscriber(ctx context.Context, notification model.Notification, timeStamp time.Time) {
	ctx, cancel := context.WithTimeout(ctx, defaultNotificationTimeout)
	defer cancel()

	jsonByte, err := json.Marshal(toWebhookPayload(notification, timeStamp))
	if err != nil {
		slog.Error("failed to marshal notification", "notification", notification, "error", err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, notification.URL, bytes.NewReader(jsonByte))
	if err != nil {
		slog.Error("failed to create a request", "url", notification.URL, "error", err)
		return
	}

	client := http.DefaultClient
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("failed to notify subscriber", "id", notification.ID, "error", err)
		return
	}
	defer resp.Body.Close()
}

// Create validates and stores a new webhook registration.
func (svc *NotificationImpl) Create(ctx context.Context, notification model.Notification) (string, error) {
	if notification.URL == "" {
		return "", ErrMissingURL
	}
	if notification.Event == "" {
		return "", ErrMissingEvent
	}
	if _, err := url.Parse(notification.URL); err != nil {
		return "", ErrBadURL
	}

	id, err := svc.repo.Create(ctx, notification)
	if err != nil {
		return "", fmt.Errorf("create notification: %w", err)
	}
	return id, nil
}

// GetByID retrieves a notification by its ID.
func (svc *NotificationImpl) GetByID(ctx context.Context, id string) (model.Notification, error) {
	n, err := svc.repo.Get(ctx, id)
	if err != nil {
		return model.Notification{}, fmt.Errorf("%w %q: %v", ErrNotificationNotFound, id, err)
	}
	return n, nil
}

// GetAll retrieves all notification registrations.
func (svc *NotificationImpl) GetAll(ctx context.Context) ([]model.Notification, error) {
	notes, err := svc.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all notifications: %w", err)
	}
	return notes, nil
}

// Delete removes a notification registration.
func (svc *NotificationImpl) Delete(ctx context.Context, id string) error {
	if err := svc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("%w %q: %v", ErrNotificationNotFound, id, err)
	}
	return nil
}

// DeleteMany removes notification registrations atomically.
func (svc *NotificationImpl) DeleteMany(ctx context.Context, ids []string) error {
	if err := svc.repo.DeleteMany(ctx, ids); err != nil {
		return fmt.Errorf("%w: %v", ErrNotificationNotFound, err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (svc *NotificationImpl) CountWebhooks(ctx context.Context) (int, error) {
	return svc.repo.CountWebhooks(ctx)
}

// noopNotifier is used when no notification service is available.
var _ Notifier = (*noopNotifier)(nil)

type noopNotifier struct{}

func (n *noopNotifier) Notify(context.Context, model.Event, string, time.Time) {}

// NoopNotifier returns a Notifier that does nothing. Useful for testing.
func NoopNotifier() Notifier {
	return &noopNotifier{}
}
