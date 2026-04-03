package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/util"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrRegistrationNotFound = errors.New("registration not found")
	ErrMissingCountry       = errors.New("country or isoCode is required")
	ErrInvalidCountry       = errors.New("invalid country or isoCode")
	ErrCountryMismatch      = errors.New("country and isoCode do not match")
)

// RegistrationService defines the business logic for managing registrations.
type RegistrationService interface {
	Create(ctx context.Context, reg model.Registration) (model.Registration, error)
	GetByID(ctx context.Context, id string) (model.Registration, error)
	GetAll(ctx context.Context) ([]model.Registration, error)
	Set(ctx context.Context, id string, reg model.Registration) error
	Update(ctx context.Context, id string, fields map[string]any) error
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
}

// CountryResolver resolves country information for validation.
type CountryResolver interface {
	GetByCode(ctx context.Context, code string) (model.Country, error)
	GetByName(ctx context.Context, name string) (model.Country, error)
}

// RegistrationImpl is an implementation of RegistrationService, utilizing a RegistrationRepo for data persistence.
type RegistrationImpl struct {
	repo      repo.RegistrationRepo
	notifier  Notifier
	countries CountryResolver
}

// Set replaces an entire registration by ID. The document must already exist.
//
// Returns:
// ErrRegistrationNotFound if the ID does not exist, or
// ErrMissingCountry if neither country nor isoCode is provided.
func (s *RegistrationImpl) Set(ctx context.Context, id string, reg model.Registration) error {
	normalizedCountry, normalizedISOCode, err := s.normalizeCountry(ctx, reg.Country, reg.IsoCode)
	if err != nil {
		return err
	}
	reg.Country = normalizedCountry
	reg.IsoCode = normalizedISOCode

	reg.LastChange = util.FormatTime(time.Now())

	if err := s.repo.Set(ctx, id, reg); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("set registration %q: %w", id, err)
	}

	s.notifier.Notify(ctx, model.EventChange, reg.IsoCode, time.Now())
	return nil
}

// NewRegistrationService initializes a RegistrationService with the provided RegistrationRepo implementation.
func NewRegistrationService(repo repo.RegistrationRepo, notifier Notifier, countryResolver CountryResolver) RegistrationService {
	check := util.MustNotNil("registration service")
	check("registration repository", repo)
	check("notifier", notifier)
	check("country resolver", countryResolver)
	return &RegistrationImpl{repo: repo, notifier: notifier, countries: countryResolver}
}

// normalizeCountry resolves the canonical country name and ISO code.
// Either field may be omitted; the missing counterpart is populated from the countries API.
func (s *RegistrationImpl) normalizeCountry(ctx context.Context, country, isoCode string) (string, string, error) {
	if country == "" && isoCode == "" {
		return "", "", ErrMissingCountry
	}
	if country != "" && isoCode != "" {
		resolved, err := s.countries.GetByCode(ctx, isoCode)
		if err != nil {
			return "", "", countryLookupError(isoCode, err)
		}
		if !strings.EqualFold(resolved.Name.Common, country) {
			return "", "", fmt.Errorf("%w: %q is not %q", ErrCountryMismatch, country, isoCode)
		}
		return resolved.Name.Common, resolved.CCA2, nil
	}
	if country != "" {
		resolved, err := s.countries.GetByName(ctx, country)
		if err != nil {
			return "", "", countryLookupError(country, err)
		}
		return resolved.Name.Common, resolved.CCA2, nil
	}

	resolved, err := s.countries.GetByCode(ctx, isoCode)
	if err != nil {
		return "", "", countryLookupError(isoCode, err)
	}
	return resolved.Name.Common, resolved.CCA2, nil
}

func countryLookupError(value string, err error) error {
	if errors.Is(err, client.ErrInvalidCountryCode) ||
		errors.Is(err, client.ErrCountryNotFound) ||
		strings.Contains(strings.ToLower(err.Error()), "country not found") ||
		strings.Contains(strings.ToLower(err.Error()), "invalid country code") {
		return fmt.Errorf("%w: %q", ErrInvalidCountry, value)
	}
	return fmt.Errorf("resolve country %q: %w", value, err)
}

// Create inserts a new registration into the repository and triggers a
// notification event. Returns the created registration or an error.
func (s *RegistrationImpl) Create(ctx context.Context, reg model.Registration) (model.Registration, error) {
	normalizedCountry, normalizedISOCode, err := s.normalizeCountry(ctx, reg.Country, reg.IsoCode)
	if err != nil {
		return model.Registration{}, err
	}
	reg.Country = normalizedCountry
	reg.IsoCode = normalizedISOCode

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

// Update partially modifies an existing registration by ID.
// Only the fields present in the map are updated, while country/isoCode are
// normalized to a canonical pair when either field changes.
func (s *RegistrationImpl) Update(ctx context.Context, id string, fields map[string]any) error {
	reg, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("get registration %q: %w", id, err)
	}

	_, hasCountry := fields["country"]
	_, hasIsoCode := fields["isoCode"]

	updatedCountry := reg.Country
	if country, ok := fields["country"].(string); ok {
		updatedCountry = country
	}

	updatedISOCode := reg.IsoCode
	if isoCode, ok := fields["isoCode"].(string); ok {
		updatedISOCode = isoCode
	}

	if hasCountry || hasIsoCode {
		normalizeCountry := updatedCountry
		normalizeISOCode := updatedISOCode
		if hasCountry && !hasIsoCode {
			normalizeISOCode = ""
		}
		if hasIsoCode && !hasCountry {
			normalizeCountry = ""
		}

		normalizedCountry, normalizedISOCode, err := s.normalizeCountry(ctx, normalizeCountry, normalizeISOCode)
		if err != nil {
			return err
		}
		fields["country"] = normalizedCountry
		fields["isoCode"] = normalizedISOCode
		updatedISOCode = normalizedISOCode
	}

	fields["lastChange"] = util.FormatTime(time.Now())

	if err := s.repo.Update(ctx, id, fields); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("update registration %q: %w", id, err)
	}

	s.notifier.Notify(ctx, model.EventChange, updatedISOCode, time.Now())
	return nil
}

// Delete removes a registration with the given ID from the repository. Returns an error if the record is not found or fails to delete.
func (s *RegistrationImpl) Delete(ctx context.Context, id string) error {
	reg, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("get registration %q: %w", id, err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("delete registration %q: %w", id, err)
	}

	s.notifier.Notify(ctx, model.EventDelete, reg.IsoCode, time.Now())
	return nil
}

// DeleteMany removes multiple registrations atomically.
func (s *RegistrationImpl) DeleteMany(ctx context.Context, ids []string) error {
	if err := s.repo.DeleteMany(ctx, ids); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %w", ErrRegistrationNotFound, err)
		}
		return fmt.Errorf("delete registrations: %w", err)
	}
	return nil
}
