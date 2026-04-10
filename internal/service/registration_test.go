package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repo"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// inMemoryRegistrationRepo is a test stub implementing RegistrationRepo.
type inMemoryRegistrationRepo struct {
	data map[string]model.Registration
}

func (r *inMemoryRegistrationRepo) Set(_ context.Context, id string, reg model.Registration) error {
	if _, ok := r.data[id]; !ok {
		return repo.ErrNotFound
	}
	reg.ID = id
	r.data[id] = reg
	return nil
}

func newInMemoryRegistrationRepo() *inMemoryRegistrationRepo {
	return &inMemoryRegistrationRepo{data: make(map[string]model.Registration)}
}

func (r *inMemoryRegistrationRepo) Create(_ context.Context, reg model.Registration) (string, error) {
	id, err := generateTestID()
	if err != nil {
		return "", err
	}
	reg.ID = id
	r.data[id] = reg
	return id, nil
}

func (r *inMemoryRegistrationRepo) Get(_ context.Context, id string) (model.Registration, error) {
	reg, ok := r.data[id]
	if !ok {
		return model.Registration{}, repo.ErrNotFound
	}
	return reg, nil
}

func (r *inMemoryRegistrationRepo) GetAll(_ context.Context) ([]model.Registration, error) {
	regs := make([]model.Registration, 0, len(r.data))
	for _, reg := range r.data {
		regs = append(regs, reg)
	}
	return regs, nil
}

func (r *inMemoryRegistrationRepo) Update(_ context.Context, id string, fields map[string]any) error {
	reg, ok := r.data[id]
	if !ok {
		return repo.ErrNotFound
	}
	if v, exists := fields["country"]; exists {
		reg.Country, _ = v.(string)
	}
	if v, exists := fields["isoCode"]; exists {
		reg.IsoCode, _ = v.(string)
	}
	r.data[id] = reg
	return nil
}

func (r *inMemoryRegistrationRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return repo.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *inMemoryRegistrationRepo) DeleteMany(_ context.Context, ids []string) error {
	for _, id := range ids {
		if _, ok := r.data[id]; !ok {
			return fmt.Errorf("%w %q", repo.ErrNotFound, id)
		}
	}
	for _, id := range ids {
		delete(r.data, id)
	}
	return nil
}

func generateTestID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// stubCountryResolver is a test stub that maps ISO codes to country names.
type stubCountryResolver struct {
	countries map[string]model.Country
}

func newStubCountryResolver() *stubCountryResolver {
	return &stubCountryResolver{
		countries: map[string]model.Country{
			"NO": {Name: struct {
				Common string `json:"common"`
			}{Common: "Norway"}, CCA2: "NO"},
			"SE": {Name: struct {
				Common string `json:"common"`
			}{Common: "Sweden"}, CCA2: "SE"},
		},
	}
}

func (r *stubCountryResolver) GetByCode(_ context.Context, code string) (model.Country, error) {
	c, ok := r.countries[code]
	if !ok {
		return model.Country{}, &client.APIError{Service: "country", Err: fmt.Errorf("%w: %q", client.ErrCountryNotFound, code)}
	}
	return c, nil
}

func (r *stubCountryResolver) GetByName(_ context.Context, name string) (model.Country, error) {
	for _, c := range r.countries {
		if c.Name.Common == name {
			return c, nil
		}
	}
	return model.Country{}, &client.APIError{Service: "country", Err: fmt.Errorf("%w: %q", client.ErrCountryNotFound, name)}
}

type recordedNotification struct {
	event   model.Event
	country string
}

type recordingNotifier struct {
	mu      sync.Mutex
	records []recordedNotification
}

func (n *recordingNotifier) Notify(_ context.Context, event model.Event, country string, _ time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.records = append(n.records, recordedNotification{event: event, country: country})
}

func (n *recordingNotifier) CheckThresholds(context.Context, string, model.DashboardFeature) {}

func (n *recordingNotifier) Last() (recordedNotification, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if len(n.records) == 0 {
		return recordedNotification{}, false
	}
	return n.records[len(n.records)-1], true
}

type noopCurrencyValidator struct{}

func (v *noopCurrencyValidator) Validate(context.Context, ...string) error { return nil }

// ==================== Tests ====================

func TestRegistrationService_Create(t *testing.T) {
	inMemoryRepo := newInMemoryRegistrationRepo()
	svc := NewRegistrationService(inMemoryRepo, NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	tests := []struct {
		name    string
		reg     model.Registration
		wantErr bool
	}{
		{
			name: "valid with country",
			reg:  model.Registration{Country: "Norway", IsoCode: "NO", Features: &model.Features{Temperature: true}},
		},
		{
			name: "valid with isoCode only",
			reg:  model.Registration{IsoCode: "NO"},
		},
		{
			name: "valid with country only",
			reg:  model.Registration{Country: "Norway"},
		},
		{
			name:    "missing both country and isoCode",
			reg:     model.Registration{},
			wantErr: true,
		},
		{
			name:    "mismatched country and isoCode",
			reg:     model.Registration{Country: "Norway", IsoCode: "SE"},
			wantErr: true,
		},
		{
			name:    "invalid country",
			reg:     model.Registration{Country: "Middle Earth"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.Create(ctx, tt.reg)
			if tt.wantErr {
				if _, ok := errors.AsType[*ErrFailedRegistration](err); !ok {
					t.Errorf("expected ErrFailedRegistration, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.ID == "" {
				t.Error("expected non-empty ID")
			}
			if result.LastChange == "" {
				t.Error("expected non-empty LastChange")
			}

			stored, err := inMemoryRepo.Get(ctx, result.ID)
			if err != nil {
				t.Fatalf("expected stored registration, got %v", err)
			}
			if stored.Country == "" {
				t.Fatal("expected normalized country to be stored")
			}
			if stored.IsoCode == "" {
				t.Fatal("expected normalized isoCode to be stored")
			}
		})
	}
}

func TestRegistrationService_Create_InvalidISOCode(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})

	_, err := svc.Create(t.Context(), model.Registration{
		IsoCode:  "j",
		Features: &model.Features{Temperature: true},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	failedErr, ok := errors.AsType[*ErrFailedRegistration](err)
	if !ok {
		t.Fatalf("expected ErrFailedRegistration, got %T: %v", err, err)
	}
	if failedErr.Error() != `isoCode "j" is invalid` {
		t.Fatalf("expected invalid isoCode message, got %q", failedErr.Error())
	}
}

func TestRegistrationService_GetByID(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "existing", id: created.ID, wantErr: false},
		{name: "not found", id: "nonexistent", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.GetByID(ctx, tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestRegistrationService_Update(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		fields  map[string]any
		wantErr bool
	}{
		{
			name:    "valid update",
			id:      created.ID,
			fields:  map[string]any{"country": "Sweden", "isoCode": "SE"},
			wantErr: false,
		},
		{
			name:    "not found",
			id:      "nonexistent",
			fields:  map[string]any{"country": "Sweden"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Update(ctx, tt.id, tt.fields)
			if (err != nil) != tt.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestRegistrationService_Update_NormalizesCountryPair(t *testing.T) {
	inMemoryRepo := newInMemoryRegistrationRepo()
	svc := NewRegistrationService(inMemoryRepo, NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// Updating only isoCode should normalize country
	err = svc.Update(ctx, created.ID, map[string]any{"isoCode": "SE"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reg, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reg.Country != "Sweden" {
		t.Errorf("expected country Sweden, got %q", reg.Country)
	}
	if reg.IsoCode != "SE" {
		t.Errorf("expected isoCode SE, got %q", reg.IsoCode)
	}

	// Updating only country should normalize isoCode
	err = svc.Update(ctx, created.ID, map[string]any{"country": "Norway"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reg, err = svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reg.IsoCode != "NO" {
		t.Errorf("expected isoCode NO, got %q", reg.IsoCode)
	}
	if reg.Country != "Norway" {
		t.Errorf("expected country Norway, got %q", reg.Country)
	}
}

func TestRegistrationService_Delete(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "existing", id: created.ID, wantErr: false},
		{name: "not found", id: "nonexistent", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Delete(ctx, tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestRegistrationService_Update_UsesExistingISOCodeForNotification(t *testing.T) {
	regRepo := newInMemoryRegistrationRepo()
	notifier := &recordingNotifier{}
	svc := NewRegistrationService(regRepo, notifier, newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	err = svc.Update(ctx, created.ID, map[string]any{"features": model.Features{Capital: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	record, ok := notifier.Last()
	if !ok {
		t.Fatal("expected notification to be recorded")
	}
	if record.event != model.EventChange {
		t.Fatalf("expected event %q, got %q", model.EventChange, record.event)
	}
	if record.country != "NO" {
		t.Fatalf("expected country %q, got %q", "NO", record.country)
	}
}

func TestRegistrationService_Delete_UsesStoredISOCodeForNotification(t *testing.T) {
	regRepo := newInMemoryRegistrationRepo()
	notifier := &recordingNotifier{}
	svc := NewRegistrationService(regRepo, notifier, newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	err = svc.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	record, ok := notifier.Last()
	if !ok {
		t.Fatal("expected notification to be recorded")
	}
	if record.event != model.EventDelete {
		t.Fatalf("expected event %q, got %q", model.EventDelete, record.event)
	}
	if record.country != "NO" {
		t.Fatalf("expected country %q, got %q", "NO", record.country)
	}
}

func TestRegistrationService_GetAll(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver(), &noopCurrencyValidator{})
	ctx := t.Context()

	regs, err := svc.GetAll(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(regs) != 0 {
		t.Errorf("expected empty list, got %d", len(regs))
	}

	_, _ = svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	_, _ = svc.Create(ctx, model.Registration{Country: "Sweden", IsoCode: "SE"})

	regs, err = svc.GetAll(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(regs) != 2 {
		t.Errorf("expected 2 registrations, got %d", len(regs))
	}
}
