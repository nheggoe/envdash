package registration

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"envdash/internal/client"
	"envdash/internal/notification"
	"envdash/internal/store"
	"envdash/internal/util"
)

var ErrNotFound = errors.New("registration not found")

type ErrFailedRegistration struct {
	reason string
}

func (err *ErrFailedRegistration) Error() string {
	return err.reason
}

// CountryResolver resolves country information for validation.
type CountryResolver interface {
	GetByCode(ctx context.Context, code string) (client.Country, error)
	GetByName(ctx context.Context, name string) (client.Country, error)
}

type CurrencyValidator interface {
	Validate(ctx context.Context, currencyCodes ...string) error
}

// Notifier publishes registration lifecycle events.
type Notifier interface {
	Notify(context.Context, notification.Event, string, time.Time)
}

// Service validates and manages dashboard registrations.
type Service struct {
	repo              Repository
	notifier          Notifier
	countryResolver   CountryResolver
	currencyValidator CurrencyValidator
}

// NewService initializes a Service with the provided Repository implementation.
func NewService(repo Repository, notifier Notifier, countryRes CountryResolver, currValid CurrencyValidator) *Service {
	check := util.MustNotNil("registration service")
	check("repository", repo)
	check("notifier", notifier)
	check("country resolver", countryRes)
	check("currency validator", currValid)
	return &Service{
		repo:              repo,
		notifier:          notifier,
		countryResolver:   countryRes,
		currencyValidator: currValid,
	}
}

// Set replaces an entire registration by ID. The document must already exist.
//
// Returns:
// ErrNotFound if the ID does not exist, or
// ErrFailedRegistration if neither country nor isoCode is provided.
func (svc *Service) Set(ctx context.Context, id string, reg Registration) error {
	if err := svc.normalizeAndValidate(ctx, &reg); err != nil {
		return err
	}

	ts := time.Now()
	reg.LastChange = util.FormatTime(ts)

	if err := svc.repo.Set(ctx, id, reg); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return fmt.Errorf("set registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, notification.EventChange, reg.ISOCode, ts)
	return nil
}

// Create inserts a new registration into the repository and triggers a
// notification event. Returns the created registration or an error.
func (svc *Service) Create(ctx context.Context, reg Registration) (Registration, error) {
	if err := svc.normalizeAndValidate(ctx, &reg); err != nil {
		return Registration{}, err
	}

	timeStamp := time.Now()
	reg.LastChange = util.FormatTime(timeStamp)

	id, err := svc.repo.Create(ctx, reg)
	if err != nil {
		return Registration{}, fmt.Errorf("create registration: %w", err)
	}

	svc.notifier.Notify(ctx, notification.EventRegister, reg.ISOCode, timeStamp)

	return Registration{
		ID:         id,
		LastChange: reg.LastChange,
	}, nil
}

// GetByID retrieves a registration record by its ID. Returns an error if the record is not found or retrieval fails.
func (svc *Service) GetByID(ctx context.Context, id string) (Registration, error) {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Registration{}, fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return Registration{}, fmt.Errorf("get registration %q: %w", id, err)
	}
	return reg, nil
}

// GetAll retrieves all registration records from the repository. Returns an error if the operation fails.
func (svc *Service) GetAll(ctx context.Context) ([]Registration, error) {
	regs, err := svc.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all registrations: %w", err)
	}
	return regs, nil
}

// Update partially modifies an existing registration by ID.
// Only the fields present in the map are updated, while country/isoCode are
// normalized to a canonical pair when either field changes.
func (svc *Service) Update(ctx context.Context, id string, fields map[string]any) error {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return fmt.Errorf("get registration %q: %w", id, err)
	}

	_, hasCountry := fields["country"]
	_, hasISOCode := fields["isoCode"]

	updatedCountry := reg.Country
	if country, ok := fields["country"].(string); ok {
		updatedCountry = country
	}

	updatedISOCode := reg.ISOCode
	if isoCode, ok := fields["isoCode"].(string); ok {
		updatedISOCode = isoCode
	}

	if hasCountry || hasISOCode {
		normalizeCountry := updatedCountry
		normalizeISOCode := updatedISOCode
		if hasCountry && !hasISOCode {
			normalizeISOCode = ""
		}
		if hasISOCode && !hasCountry {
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
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return fmt.Errorf("update registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, notification.EventChange, updatedISOCode, ts)
	return nil
}

// Delete removes a registration with the given ID from the repository. Returns an error if the record is not found or fails to delete.
func (svc *Service) Delete(ctx context.Context, id string) error {
	reg, err := svc.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return fmt.Errorf("get registration %q: %w", id, err)
	}

	if err := svc.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNotFound, id)
		}
		return fmt.Errorf("delete registration %q: %w", id, err)
	}

	svc.notifier.Notify(ctx, notification.EventDelete, reg.ISOCode, time.Now())
	return nil
}

// DeleteMany removes multiple registrations atomically.
func (svc *Service) DeleteMany(ctx context.Context, ids []string) error {
	if err := svc.repo.DeleteMany(ctx, ids); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %w", ErrNotFound, err)
		}
		return fmt.Errorf("delete registrations: %w", err)
	}
	return nil
}

func (svc *Service) normalizeAndValidate(ctx context.Context, reg *Registration) error {
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		normalizedCountry, normalizedISOCode, err := svc.normalizeCountry(gCtx, reg.Country, reg.ISOCode)
		if err != nil {
			return err
		}
		reg.Country = normalizedCountry
		reg.ISOCode = normalizedISOCode
		return nil
	})

	g.Go(func() error {
		return svc.validateCurrencies(gCtx, reg)
	})

	return g.Wait()
}

func (svc *Service) validateCurrencies(ctx context.Context, reg *Registration) error {
	if reg.Features == nil || len(reg.Features.TargetCurrencies) == 0 {
		return nil
	}

	err := svc.currencyValidator.Validate(ctx, reg.Features.TargetCurrencies...)
	if err == nil {
		return nil
	}
	if errors.Is(err, client.ErrCurrencyInvalid) {
		return &ErrFailedRegistration{reason: err.Error()}
	}
	return fmt.Errorf("validate currencies: %w", err)
}

// normalizeCountry resolves the canonical country name and ISO code.
// Either field may be omitted; the missing counterpart is populated from the countryResolver API.
func (svc *Service) normalizeCountry(ctx context.Context, country, isoCode string) (string, string, error) {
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

	var resolved client.Country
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
	if !util.IsValidCountryCode(normalized) {
		return "", invalidISOCodeError(trimmed)
	}
	return normalized, nil
}

func (svc *Service) resolveByCode(ctx context.Context, code string) (client.Country, error) {
	normalized, err := normalizeISOCode(code)
	if err != nil {
		return client.Country{}, err
	}

	c, err := svc.countryResolver.GetByCode(ctx, normalized)
	if err != nil {
		if errors.Is(err, client.ErrCountryNotFound) {
			return client.Country{}, invalidISOCodeError(normalized)
		}
		return client.Country{}, fmt.Errorf("resolve country by code %q: %w", normalized, err)
	}
	return c, nil
}

func (svc *Service) resolveByName(ctx context.Context, name string) (client.Country, error) {
	c, err := svc.countryResolver.GetByName(ctx, name)
	if err != nil {
		if errors.Is(err, client.ErrCountryNotFound) {
			return client.Country{}, invalidCountryError(name)
		}
		return client.Country{}, fmt.Errorf("resolve country by name %q: %w", name, err)
	}
	return c, nil
}
