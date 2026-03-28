package service

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/util"
	"errors"
	"fmt"
	"time"
)

var (
	ErrRegistrationNotFound = errors.New("registration not found")
	ErrMissingCountry       = errors.New("country or isoCode is required")
)

// RegistrationService defines the business logic for managing registrations.
type RegistrationService interface {
	Create(ctx context.Context, reg model.Registration) (model.Registration, error)
	GetByID(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Set(ctx context.Context, id string, reg model.Registration) error
	Update(ctx context.Context, id string, reg model.Registration) error
	Delete(ctx context.Context, id string) error
}

// RegistrationImpl is an implementation of RegistrationService, utilizing a RegistrationRepo for data persistence.
type RegistrationImpl struct {
	repo     repo.RegistrationRepo
	notifier Notifier
}

func (s *RegistrationImpl) Set(ctx context.Context, id string, reg model.Registration) error {
	panic("implement me")
}

// NewRegistrationService initializes a RegistrationService with the provided RegistrationRepo implementation.
func NewRegistrationService(repo repo.RegistrationRepo, notifier Notifier) RegistrationService {
	return &RegistrationImpl{repo: repo, notifier: notifier}
}

// Create inserts a new registration into the repository and triggers a
// notification event. Returns the created registration or an error.
func (s *RegistrationImpl) Create(ctx context.Context, reg model.Registration) (model.Registration, error) {
	if reg.Country == "" && reg.IsoCode == "" {
		return model.Registration{}, ErrMissingCountry
	}

	timeStamp := time.Now()
	reg.LastChange = util.FormatTime(timeStamp)

	id, err := s.repo.Create(ctx, reg)
	if err != nil {
		return model.Registration{}, fmt.Errorf("create registration: %w", err)
	}

	s.notifier.Notify(ctx, model.EventRegister, reg.IsoCode, timeStamp)

	return model.Registration{
		ID:         id,
		LastChange: reg.LastChange,
	}, nil
}

// GetByID retrieves a registration record by its ID. Returns an error if the record is not found or retrieval fails.
func (s *RegistrationImpl) GetByID(ctx context.Context, id string) (model.Registration, error) {
	reg, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return model.Registration{}, fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return model.Registration{}, fmt.Errorf("get registration %q: %w", id, err)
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

	timeStamp := time.Now()
	reg.LastChange = util.FormatTime(timeStamp)

	if err := s.repo.Update(ctx, id, reg); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("update registration %q: %w", id, err)
	}

	s.notifier.Notify(ctx, model.EventChange, reg.IsoCode, timeStamp)
	return nil
}

// Delete removes a registration with the given ID from the repository. Returns an error if the record is not found or fails to delete.
func (s *RegistrationImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("delete registration %q: %w", id, err)
	}

	s.notifier.Notify(ctx, model.EventDelete, "", time.Now())
	return nil
}
