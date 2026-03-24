package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"envdash/internal/model"
	"errors"
	"testing"
)

// inMemoryRegistrationRepo is a test stub implementing RegistrationRepo.
type inMemoryRegistrationRepo struct {
	data map[string]model.Registration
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
		return model.Registration{}, ErrRegistrationNotFound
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

func (r *inMemoryRegistrationRepo) Update(_ context.Context, id string, reg model.Registration) error {
	if _, ok := r.data[id]; !ok {
		return ErrRegistrationNotFound
	}
	reg.ID = id
	r.data[id] = reg
	return nil
}

func (r *inMemoryRegistrationRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return ErrRegistrationNotFound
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

// noopNotificationRepo is a test stub implementing NotificationRepo.
type noopNotificationRepo struct{}

func (n *noopNotificationRepo) GetNotificationByEvent(_ context.Context, _ string) ([]model.Notification, error) {
	return nil, nil
}

// ==================== Tests ====================

func TestRegistrationService_Create(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), &noopNotificationRepo{})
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
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), &noopNotificationRepo{})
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
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), &noopNotificationRepo{})
	ctx := t.Context()

	created, err := svc.Create(ctx, model.Registration{Country: "Norway", IsoCode: "NO"})
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		reg     model.Registration
		wantErr bool
	}{
		{
			name:    "valid update",
			id:      created.ID,
			reg:     model.Registration{Country: "Sweden", IsoCode: "SE"},
			wantErr: false,
		},
		{
			name:    "not found",
			id:      "nonexistent",
			reg:     model.Registration{Country: "Sweden", IsoCode: "SE"},
			wantErr: true,
		},
		{
			name:    "missing country and isoCode",
			id:      created.ID,
			reg:     model.Registration{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Update(ctx, tt.id, tt.reg)
			if (err != nil) != tt.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestRegistrationService_Delete(t *testing.T) {
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), &noopNotificationRepo{})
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
	svc := NewRegistrationService(newInMemoryRegistrationRepo(), &noopNotificationRepo{})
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
