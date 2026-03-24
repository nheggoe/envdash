package service

import (
	"context"
	"envdash/internal/model"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const timeFormat = "20060102 15:04" // YYYYMMDD HH:MM see https://pkg.go.dev/time#Time.Format

var (
	ErrRegistrationNotFound = errors.New("registration not found")
	ErrMissingCountry       = errors.New("country or isoCode is required")
)

// RegistrationRepo defines the persistence contract for registrations.
type RegistrationRepo interface {
	Create(ctx context.Context, reg model.Registration) (string, error)
	Get(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Update(ctx context.Context, id string, reg model.Registration) error
	Delete(ctx context.Context, id string) error
}

// NotificationRepo defines what the service needs from the notifications database.
type NotificationRepo interface {
	GetNotificationByEvent(ctx context.Context, event string) ([]model.Notification, error)
}

// RegistrationService defines the business logic for managing registrations.
type RegistrationService interface {
	Create(ctx context.Context, reg model.Registration) (model.Registration, error)
	GetByID(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Update(ctx context.Context, id string, reg model.Registration) error
	Delete(ctx context.Context, id string) error
}

// RegistrationImpl is an implementation of RegistrationService, utilizing a RegistrationRepo for data persistence.
type RegistrationImpl struct {
	repo         RegistrationRepo
	notification NotificationRepo
}

// NewRegistrationService initializes a RegistrationService with the provided RegistrationRepo implementation.
func NewRegistrationService(repo RegistrationRepo, note NotificationRepo) RegistrationService {
	return &RegistrationImpl{repo: repo, notification: note}
}

// notify triggers webhook notifications for a specific event (POST, PUT, or DELETE).
// It retrieves all registered webhooks for the given event type and sends an asynchronous HTTP POST resuest to each subscriber.
func (s *RegistrationImpl) notify(ctx context.Context, event string, regID string) {
	notes, err := s.notification.GetNotificationByEvent(ctx, event)
	if err != nil {
		return
	}

	for _, n := range notes {
		go func(url string) {
			// #nosec G107 - The URL comes from our own Firestore database and is controlled.
			resp, err := http.Post(url, "application/json", nil)
			if err != nil {
				return
			}
			defer func() { _ = resp.Body.Close() }()
		}(n.URL)
	}
}

// Create inserts a new registration into the repository, validating required fields, and returns the stored object or an error.
func (s *RegistrationImpl) Create(ctx context.Context, reg model.Registration) (model.Registration, error) {
	if reg.Country == "" && reg.IsoCode == "" {
		return model.Registration{}, ErrMissingCountry
	}

	reg.LastChange = time.Now().Format(timeFormat)

	id, err := s.repo.Create(ctx, reg)
	if err != nil {
		return model.Registration{}, fmt.Errorf("create registration: %w", err)
	}

	s.notify(ctx, "POST", id)
	return model.Registration{
		ID:         id,
		LastChange: reg.LastChange,
	}, nil
}

// GetByID retrieves a registration record by its ID. Returns an error if the record is not found or retrieval fails.
func (s *RegistrationImpl) GetByID(ctx context.Context, id string) (model.Registration, error) {
	reg, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Registration{}, fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	return reg, nil
}

// GetAll retrieves all registration records from the repository. Returns an error if the operation fails.
func (s *RegistrationImpl) GetAll(ctx context.Context) ([]model.Registration, error) {
	regs, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all registrations: %w", err)
	}
	return regs, nil
}

// Update modifies an existing registration by ID. Returns an error if the record is not found or the input is invalid.
func (s *RegistrationImpl) Update(ctx context.Context, id string, reg model.Registration) error {
	if reg.Country == "" && reg.IsoCode == "" {
		return ErrMissingCountry
	}

	reg.LastChange = time.Now().Format(timeFormat)

	if err := s.repo.Update(ctx, id, reg); err != nil {
		return fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	s.notify(ctx, "PUT", id)
	return nil
}

// Delete removes a registration with the given ID from the repository. Returns an error if the record is not found or fails to delete.
func (s *RegistrationImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	s.notify(ctx, "DELETE", id)
	return nil
}
