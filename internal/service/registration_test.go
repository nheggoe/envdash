package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"envdash/internal/model"
	"envdash/internal/repo"
	"errors"
	"testing"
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
		return model.Country{}, errors.New("country not found")
	}
	return c, nil
}

func (r *stubCountryResolver) GetByName(_ context.Context, name string) (model.Country, error) {
	for _, c := range r.countries {
		if c.Name.Common == name {
			return c, nil
		}
	}
	return model.Country{}, errors.New("country not found")
}

// ==================== Tests ====================

func TestRegistrationService_Create(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver())
	ctx := t.Context()

	tests := []struct {
		name    string
		reg     model.Registration
		wantErr error
	}{
		{
			name:    "valid with country",
			reg:     model.Registration{Country: "Norway", IsoCode: "NO", Features: &model.Features{Temperature: true}},
			wantErr: nil,
		},
		{
			name:    "valid with isoCode only",
			reg:     model.Registration{IsoCode: "NO"},
			wantErr: nil,
		},
		{
			name:    "valid with country only",
			reg:     model.Registration{Country: "Norway"},
			wantErr: nil,
		},
		{
			name:    "missing both country and isoCode",
			reg:     model.Registration{},
			wantErr: ErrMissingCountry,
		},
		{
			name:    "mismatched country and isoCode",
			reg:     model.Registration{Country: "Norway", IsoCode: "SE"},
			wantErr: ErrCountryMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.Create(ctx, tt.reg)
			if tt.wantErr != nil {
				if err == nil || !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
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
		})
	}
}

func TestRegistrationService_GetByID(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver())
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
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver())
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

func TestRegistrationService_Update_ClearsStaleField(t *testing.T) {
	repo := newInMemoryRegistrationRepo()
	svc := NewRegistrationService(repo, NoopNotifier(), newStubCountryResolver())
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// Updating only isoCode should clear country to avoid stale mismatch
	err = svc.Update(ctx, created.ID, map[string]any{"isoCode": "SE"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reg, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reg.Country != "" {
		t.Errorf("expected country to be cleared, got %q", reg.Country)
	}
	if reg.IsoCode != "SE" {
		t.Errorf("expected isoCode SE, got %q", reg.IsoCode)
	}

	// Updating only country should clear isoCode
	err = svc.Update(ctx, created.ID, map[string]any{"country": "Sweden"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reg, err = svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reg.IsoCode != "" {
		t.Errorf("expected isoCode to be cleared, got %q", reg.IsoCode)
	}
	if reg.Country != "Sweden" {
		t.Errorf("expected country Sweden, got %q", reg.Country)
	}
}

func TestRegistrationService_Delete(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver())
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

func TestRegistrationService_GetAll(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), NoopNotifier(), newStubCountryResolver())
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
