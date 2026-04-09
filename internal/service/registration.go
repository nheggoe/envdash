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

	"golang.org/x/sync/errgroup"
)

var ErrRegistrationNotFound = errors.New("registration not found")

type ErrFailedRegistration struct {
	reason string
}

func (err *ErrFailedRegistration) Error() string {
	return err.reason
}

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

type CurrencyValidator interface {
	Validate(ctx context.Context, currencyCodes ...string) error
}

// RegistrationImpl is an implementation of RegistrationService, utilizing a RegistrationRepo for data persistence.
type RegistrationImpl struct {
	repo              repo.RegistrationRepo
	notifier          Notifier
	countryResolver   CountryResolver
	currencyValidator CurrencyValidator
}

// NewRegistrationService initializes a RegistrationService with the provided RegistrationRepo implementation.
func NewRegistrationService(repo repo.RegistrationRepo, notifier Notifier, countryRes CountryResolver, currValid CurrencyValidator) *RegistrationImpl {
	check := util.MustNotNil("registration service")
	check("repository", repo)
	check("notifier", notifier)
	check("country resolver", countryRes)
	check("currency validator", currValid)
	return &RegistrationImpl{
		repo:              repo,
		notifier:          notifier,
		countryResolver:   countryRes,
		currencyValidator: currValid,
	}
}

// Set replaces an entire registration by ID. The document must already exist.
//
// Returns:
// ErrRegistrationNotFound if the ID does not exist, or
// ErrFailedRegistration if neither country nor isoCode is provided.
func (svc *RegistrationImpl) Set(ctx context.Context, id string, reg model.Registration) error {
	if err := svc.normalizeAndValidate(ctx, &reg); err != nil {
		return err
	}

	ts := time.Now()
	reg.LastChange = util.FormatTime(ts)

	if err := svc.repo.Set(ctx, id, reg); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("set registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, model.EventChange, reg.IsoCode, ts)
	return nil
}

// Create inserts a new registration into the repository and triggers a
// notification event. Returns the created registration or an error.
func (svc *RegistrationImpl) Create(ctx context.Context, reg model.Registration) (model.Registration, error) {
	if err := svc.normalizeAndValidate(ctx, &reg); err != nil {
		return model.Registration{}, err
	}

	timeStamp := time.Now()
	reg.LastChange = util.FormatTime(timeStamp)

	id, err := svc.repo.Create(ctx, reg)
	if err != nil {
		return model.Registration{}, fmt.Errorf("create registration: %w", err)
	}

	svc.notifier.Notify(ctx, model.EventRegister, reg.IsoCode, timeStamp)

	return model.Registration{
		ID:         id,
		LastChange: reg.LastChange,
	}, nil
}

// GetByID retrieves a registration record by its ID. Returns an error if the record is not found or retrieval fails.
func (svc *RegistrationImpl) GetByID(ctx context.Context, id string) (model.Registration, error) {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return model.Registration{}, fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
		}
		return model.Registration{}, fmt.Errorf("get registration %q: %w", id, err)
	}
	return reg, nil
}

// GetAll retrieves all registration records from the repository. Returns an error if the operation fails.
func (svc *RegistrationImpl) GetAll(ctx context.Context) ([]model.Registration, error) {
	regs, err := svc.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all registrations: %w", err)
	}
	return regs, nil
}

// Update partially modifies an existing registration by ID.
// Only the fields present in the map are updated, while country/isoCode are
// normalized to a canonical pair when either field changes.
func (svc *RegistrationImpl) Update(ctx context.Context, id string, fields map[string]any) error {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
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

		normalizedCountry, normalizedISOCode, err := svc.normalizeCountry(ctx, normalizeCountry, normalizeISOCode)
		if err != nil {
			return err
		}
		fields["country"] = normalizedCountry
		fields["isoCode"] = normalizedISOCode
		updatedISOCode = normalizedISOCode
	}

	ts := time.Now()

	fields["lastChange"] = util.FormatTime(ts)

	if err := svc.repo.Update(ctx, id, fields); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("update registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, model.EventChange, updatedISOCode, ts)
	return nil
}

// Delete removes a registration with the given ID from the repository. Returns an error if the record is not found or fails to delete.
func (svc *RegistrationImpl) Delete(ctx context.Context, id string) error {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("get registration %q: %w", id, err)
	}

	if err := svc.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrRegistrationNotFound, id)
		}
		return fmt.Errorf("delete registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, model.EventDelete, reg.IsoCode, time.Now())
	return nil
}

// DeleteMany removes multiple registrations atomically.
func (svc *RegistrationImpl) DeleteMany(ctx context.Context, ids []string) error {
	if err := svc.repo.DeleteMany(ctx, ids); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return fmt.Errorf("%w: %w", ErrRegistrationNotFound, err)
		}
		return fmt.Errorf("delete registrations: %w", err)
	}
	return nil
}

func (svc *RegistrationImpl) normalizeAndValidate(ctx context.Context, reg *model.Registration) error {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		normalizedCountry, normalizedISOCode, err := svc.normalizeCountry(gCtx, reg.Country, reg.IsoCode)
		if err != nil {
			return err
		}
		reg.Country = normalizedCountry
		reg.IsoCode = normalizedISOCode
		return nil
	})

	g.Go(func() error {
		return svc.validateCurrencies(gCtx, reg)
	})

	return g.Wait()
}

func (svc *RegistrationImpl) validateCurrencies(ctx context.Context, reg *model.Registration) error {
	if reg.Features == nil || len(reg.Features.TargetCurrencies) == 0 {
		return nil
	}

	if err := svc.currencyValidator.Validate(ctx, reg.Features.TargetCurrencies...); err != nil {
		return &ErrFailedRegistration{reason: err.Error()}
	}
	return nil
}

// normalizeCountry resolves the canonical country name and ISO code.
// Either field may be omitted; the missing counterpart is populated from the countryResolver API.
func (svc *RegistrationImpl) normalizeCountry(ctx context.Context, country, isoCode string) (string, string, error) {
	if country == "" && isoCode == "" {
		return "", "", &ErrFailedRegistration{reason: "country or isoCode is required"}
	}

	if country != "" && isoCode != "" {
		resolved, err := svc.resolveByCode(ctx, isoCode)
		if err != nil {
			return "", "", err
		}
		if !strings.EqualFold(resolved.Name.Common, country) {
			return "", "", &ErrFailedRegistration{reason: fmt.Sprintf("country and isoCode do not match: %q is not %q", country, isoCode)}
		}
		return resolved.Name.Common, resolved.CCA2, nil
	}

	var resolved model.Country
	var err error
	if country != "" {
		resolved, err = svc.resolveByName(ctx, country)
	} else {
		resolved, err = svc.resolveByCode(ctx, isoCode)
	}
	if err != nil {
		return "", "", err
	}
	return resolved.Name.Common, resolved.CCA2, nil
}

func invalidISOCodeError(code string) *ErrFailedRegistration {
	return &ErrFailedRegistration{reason: fmt.Sprintf("isoCode %q is invalid", strings.TrimSpace(code))}
}

func invalidCountryError(name string) *ErrFailedRegistration {
	return &ErrFailedRegistration{reason: fmt.Sprintf("country %q is invalid", strings.TrimSpace(name))}
}

func normalizeISOCode(code string) (string, error) {
	trimmed := strings.TrimSpace(code)
	normalized := strings.ToUpper(trimmed)
	if len(normalized) != 2 {
		return "", invalidISOCodeError(trimmed)
	}
	for _, r := range normalized {
		if r < 'A' || r > 'Z' {
			return "", invalidISOCodeError(trimmed)
		}
	}
	return normalized, nil
}

func (svc *RegistrationImpl) resolveByCode(ctx context.Context, code string) (model.Country, error) {
	normalized, err := normalizeISOCode(code)
	if err != nil {
		return model.Country{}, err
	}

	c, err := svc.countryResolver.GetByCode(ctx, normalized)
	if err != nil {
		if errors.Is(err, client.ErrCountryNotFound) {
			return model.Country{}, invalidISOCodeError(normalized)
		}
		if apiErr, ok := errors.AsType[*client.APIError](err); ok {
			return model.Country{}, &ErrFailedRegistration{reason: apiErr.Error()}
		}
		return model.Country{}, err
	}
	return c, nil
}

func (svc *RegistrationImpl) resolveByName(ctx context.Context, name string) (model.Country, error) {
	c, err := svc.countryResolver.GetByName(ctx, name)
	if err != nil {
		if errors.Is(err, client.ErrCountryNotFound) {
			return model.Country{}, invalidCountryError(name)
		}
		if apiErr, ok := errors.AsType[*client.APIError](err); ok {
			return model.Country{}, &ErrFailedRegistration{reason: apiErr.Error()}
		}
		return model.Country{}, err
	}
	return c, nil
}
