package service

import (
	"context"
	"envdash/internal/model"
	"errors"
	"fmt"
	"time"
)

const timeFormat = "20060102 15:04"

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

// RegistrationService defines the business logic for managing registrations.
type RegistrationService interface {
	Create(ctx context.Context, reg model.Registration) (model.Registration, error)
	GetByID(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Update(ctx context.Context, id string, reg model.Registration) error
	Delete(ctx context.Context, id string) error
}

type RegistrationImpl struct {
	repo RegistrationRepo
}

func NewRegistrationService(repo RegistrationRepo) RegistrationService {
	return &RegistrationImpl{repo: repo}
}

func (s *RegistrationImpl) Create(ctx context.Context, reg model.Registration) (model.Registration, error) {
	if reg.Country == "" && reg.IsoCode == "" {
		return model.Registration{}, ErrMissingCountry
	}

	reg.LastChange = time.Now().Format(timeFormat)

	id, err := s.repo.Create(ctx, reg)
	if err != nil {
		return model.Registration{}, fmt.Errorf("create registration: %w", err)
	}

	return model.Registration{
		ID:         id,
		LastChange: reg.LastChange,
	}, nil
}

func (s *RegistrationImpl) GetByID(ctx context.Context, id string) (model.Registration, error) {
	reg, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Registration{}, fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	return reg, nil
}

func (s *RegistrationImpl) GetAll(ctx context.Context) ([]model.Registration, error) {
	regs, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all registrations: %w", err)
	}
	return regs, nil
}

func (s *RegistrationImpl) Update(ctx context.Context, id string, reg model.Registration) error {
	if reg.Country == "" && reg.IsoCode == "" {
		return ErrMissingCountry
	}

	reg.LastChange = time.Now().Format(timeFormat)

	if err := s.repo.Update(ctx, id, reg); err != nil {
		return fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	return nil
}

func (s *RegistrationImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("%w %q: %v", ErrRegistrationNotFound, id, err)
	}
	return nil
}
