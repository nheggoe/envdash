package service

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/util"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
)

const defaultNotificationTimeout = 5 * time.Second

// Notifier is the interface for firing webhook events.
// Any service that needs to trigger notifications depends on this.
type Notifier interface {
	Notify(ctx context.Context, event model.Event, country string, timeStamp time.Time)
	CheckThresholds(ctx context.Context, isoCode string, features model.DashboardFeature)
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

var _ NotificationService = (*NotificationImpl)(nil)

// NotificationImpl implements NotificationService.
type NotificationImpl struct {
	repo repo.NotificationRepo
}

// NewNotificationService initializes a NotificationService with the provided repo.
func NewNotificationService(repo repo.NotificationRepo) NotificationService {
	check := util.MustNotNil("notification service")
	check("notification repository", repo)
	return &NotificationImpl{repo: repo}
}

func postToSubscriber(ctx context.Context, notification model.Notification, payload webhookPayload) {
	ctx, cancel := context.WithTimeout(ctx, defaultNotificationTimeout)
	defer cancel()

	jsonByte, err := json.Marshal(payload)
	if err != nil {
		slog.Error("failed to marshal notification",
			slog.String("id", notification.ID),
			slog.Any("err", err),
		)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, notification.URL, bytes.NewReader(jsonByte))
	if err != nil {
		slog.Error("failed to create a request",
			slog.String("id", notification.ID),
			slog.Any("err", err),
		)
		return
	}

	client := http.DefaultClient
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("failed to notify subscriber",
			slog.String("id", notification.ID),
			slog.Any("err", err),
		)
		return
	}
	defer resp.Body.Close()
}

// Create validates and stores a new webhook registration.
func (svc *NotificationImpl) Create(ctx context.Context, notification model.Notification) (string, error) {
	if err := notification.Validate(); err != nil {
		return "", err
	}
	return svc.repo.Create(ctx, notification)
}

// GetByID retrieves a notification by its ID.
func (svc *NotificationImpl) GetByID(ctx context.Context, id string) (model.Notification, error) {
	n, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return model.Notification{}, fmt.Errorf("%w %q", ErrNotificationNotFound, id)
		}
		return model.Notification{}, fmt.Errorf("get notification %q: %w", id, err)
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
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrNotificationNotFound, id)
		}
		return fmt.Errorf("delete notification %q: %w", id, err)
	}
	return nil
}

// DeleteMany removes notification registrations atomically.
func (svc *NotificationImpl) DeleteMany(ctx context.Context, ids []string) error {
	if err := svc.repo.DeleteMany(ctx, ids); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %w", ErrNotificationNotFound, err)
		}
		return fmt.Errorf("delete notifications: %w", err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (svc *NotificationImpl) CountWebhooks(ctx context.Context) (int, error) {
	return svc.repo.CountWebhooks(ctx)
}

// CheckThresholds evaluates threshold-based webhook triggers against dashboard features.
func (svc *NotificationImpl) CheckThresholds(ctx context.Context, isoCode string, features model.DashboardFeature) {
	notes, err := svc.repo.GetByEvent(ctx, model.EventThreshold)
	if err != nil {
		slog.Error("failed to fetch threshold notifications", slog.Any("err", err))
		return
	}

	ctx = context.WithoutCancel(ctx)
	timeStamp := time.Now()

	for _, n := range notes {
		if !matchesCountry(n.CountryISOCode, isoCode) {
			continue
		}
		if n.Threshold == nil {
			continue
		}
		measuredValue, matched := matchesThreshold(n, features)
		if matched {
			go postToSubscriber(ctx, n, toWebhookPayload(n, isoCode, timeStamp, &webhookPayloadDetails{
				Field:         string(n.Threshold.Field),
				Operator:      string(n.Threshold.Operator),
				Threshold:     *n.Threshold.Value,
				MeasuredValue: measuredValue,
			}))
		}
	}
}

func matchesCountry(filterCountryISOCode, eventCountryISOCode string) bool {
	return filterCountryISOCode == "" || strings.EqualFold(filterCountryISOCode, eventCountryISOCode)
}

func matchesThreshold(n model.Notification, f model.DashboardFeature) (float64, bool) {
	measuredValue, ok := thresholdMeasuredValue(n.Threshold.Field, f)
	if !ok {
		return 0, false
	}
	return measuredValue, compare(measuredValue, n.Threshold.Operator, *n.Threshold.Value)
}

func thresholdMeasuredValue(field model.ThresholdField, f model.DashboardFeature) (float64, bool) {
	switch field {
	case model.FieldPm25:
		if f.AirQuality == nil {
			return 0, false
		}
		return f.AirQuality.PM25, true
	case model.FieldPm10:
		if f.AirQuality == nil {
			return 0, false
		}
		return f.AirQuality.PM10, true
	case model.FieldTemperature:
		if f.Temperature == nil {
			return 0, false
		}
		return *f.Temperature, true
	case model.FieldPrecipitation:
		if f.Precipitation == nil {
			return 0, false
		}
		return *f.Precipitation, true
	default:
		return 0, false
	}
}

func compare(val float64, op model.Operator, threshold float64) bool {
	switch op {
	case model.OperatorLessThan:
		return val < threshold
	case model.OperatorLessThanEqual:
		return val <= threshold
	case model.OperatorGreaterThan:
		return val > threshold
	case model.OperatorGreaterThanEqual:
		return val >= threshold
	default:
		return false
	}
}

// Notify dispatches webhook POSTs to all registered listeners matching the event and country.
func (svc *NotificationImpl) Notify(ctx context.Context, event model.Event, countryISOCode string, timeStamp time.Time) {
	subscribers, err := svc.repo.GetByEvent(ctx, event)
	if err != nil {
		slog.Error("failed to fetch subscribers",
			slog.String("event", string(event)),
			slog.Any("err", err),
		)
		return
	}

	ctx = context.WithoutCancel(ctx)

	for _, sub := range subscribers {
		if matchesCountry(sub.CountryISOCode, countryISOCode) {
			go postToSubscriber(ctx, sub, toWebhookPayload(sub, countryISOCode, timeStamp, nil))
		}
	}
}

type webhookPayload struct {
	ID      string                 `json:"id"`
	Country string                 `json:"country"`
	Event   model.Event            `json:"event"`
	Time    string                 `json:"time"`
	Details *webhookPayloadDetails `json:"details,omitzero"`
}

type webhookPayloadDetails struct {
	Field         string  `json:"field"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	MeasuredValue float64 `json:"measuredValue"`
}

func toWebhookPayload(notification model.Notification, countryISOCode string, timeStamp time.Time, details *webhookPayloadDetails) webhookPayload {
	return webhookPayload{
		ID:      notification.ID,
		Country: countryISOCode,
		Event:   notification.Event,
		Time:    util.FormatTime(timeStamp),
		Details: details,
	}
}

// ==================== No op notifier ====================

// noopNotifier is used when no notification service is available.
var _ Notifier = (*noopNotifier)(nil)

type noopNotifier struct{}

func (*noopNotifier) Notify(context.Context, model.Event, string, time.Time)          {}
func (*noopNotifier) CheckThresholds(context.Context, string, model.DashboardFeature) {}

// NoopNotifier returns a Notifier that does nothing. Useful for testing.
func NoopNotifier() Notifier {
	return &noopNotifier{}
}
