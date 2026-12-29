package notification

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"envdash/internal/store"
	"envdash/internal/util"
)

var ErrNotFound = errors.New("notification not found")

const defaultNotificationTimeout = 5 * time.Second

// Measurements contains the enabled readings for a single dashboard request.
type Measurements map[ThresholdField]float64

// Service manages webhook subscriptions and delivers events.
type Service struct {
	repo Repository
}

// NewService initializes a Service with the provided repo.
func NewService(repo Repository) *Service {
	check := util.MustNotNil("notification service")
	check("notification repository", repo)
	return &Service{repo: repo}
}

func postToSubscriber(ctx context.Context, notification Notification, payload webhookPayload) {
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

	req.Header.Set("Content-Type", "application/json")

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
func (svc *Service) Create(ctx context.Context, notification Notification) (string, error) {
	if err := notification.Validate(); err != nil {
		return "", err
	}
	return svc.repo.Create(ctx, notification)
}

// GetByID retrieves a notification by its ID.
func (svc *Service) GetByID(ctx context.Context, id string) (Notification, error) {
	n, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Notification{}, fmt.Errorf("%w %q", ErrNotFound, id)
		}
		return Notification{}, fmt.Errorf("get notification %q: %w", id, err)
	}
	return n, nil
}

// GetAll retrieves all notification registrations.
func (svc *Service) GetAll(ctx context.Context) ([]Notification, error) {
	notes, err := svc.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all notifications: %w", err)
	}
	return notes, nil
}

// Delete removes a notification registration.
func (svc *Service) Delete(ctx context.Context, id string) error {
	if err := svc.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrNotFound, id)
		}
		return fmt.Errorf("delete notification %q: %w", id, err)
	}
	return nil
}

// DeleteMany removes notification registrations atomically.
func (svc *Service) DeleteMany(ctx context.Context, ids []string) error {
	if err := svc.repo.DeleteMany(ctx, ids); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %w", ErrNotFound, err)
		}
		return fmt.Errorf("delete notifications: %w", err)
	}
	return nil
}

// CountWebhooks returns the total number of registered webhooks.
func (svc *Service) CountWebhooks(ctx context.Context) (int, error) {
	return svc.repo.CountWebhooks(ctx)
}

// CheckThresholds evaluates threshold-based webhook triggers against dashboard features.
func (svc *Service) CheckThresholds(ctx context.Context, isoCode string, readings Measurements) {
	notes, err := svc.repo.GetByEvent(ctx, EventThreshold)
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
		measuredValue, matched := matchesThreshold(n, readings)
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

func matchesThreshold(n Notification, readings Measurements) (float64, bool) {
	measuredValue, ok := readings[n.Threshold.Field]
	if !ok {
		return 0, false
	}
	return measuredValue, compare(measuredValue, n.Threshold.Operator, *n.Threshold.Value)
}

func compare(val float64, op Operator, threshold float64) bool {
	switch op {
	case OperatorLessThan:
		return val < threshold
	case OperatorLessThanEqual:
		return val <= threshold
	case OperatorGreaterThan:
		return val > threshold
	case OperatorGreaterThanEqual:
		return val >= threshold
	default:
		return false
	}
}

// Notify dispatches webhook POSTs to all registered listeners matching the event and country.
func (svc *Service) Notify(ctx context.Context, event Event, countryISOCode string, timeStamp time.Time) {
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
	Event   Event                  `json:"event"`
	Time    string                 `json:"time"`
	Details *webhookPayloadDetails `json:"details,omitzero"`
}

type webhookPayloadDetails struct {
	Field         string  `json:"field"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	MeasuredValue float64 `json:"measuredValue"`
}

func toWebhookPayload(notification Notification, countryISOCode string, timeStamp time.Time, details *webhookPayloadDetails) webhookPayload {
	return webhookPayload{
		ID:      notification.ID,
		Country: countryISOCode,
		Event:   notification.Event,
		Time:    util.FormatTime(timeStamp),
		Details: details,
	}
}
