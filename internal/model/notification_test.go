package model

import (
	"errors"
	"testing"
)

func TestNotification_Validate(t *testing.T) {
	valid := Notification{URL: "https://example.com", Event: EventRegister}

	tests := []struct {
		name    string
		notif   Notification
		wantErr error
	}{
		{
			name:    "valid notification",
			notif:   valid,
			wantErr: nil,
		},
		{
			name:    "missing URL",
			notif:   Notification{Event: EventRegister},
			wantErr: ErrMissingURL,
		},
		{
			name:    "missing event",
			notif:   Notification{URL: "https://example.com"},
			wantErr: ErrMissingEvent,
		},
		{
			name:    "invalid country code",
			notif:   Notification{URL: "https://example.com", Event: EventRegister, CountryISOCode: "123"},
			wantErr: ErrInvalidCountryCode,
		},
		{
			name: "valid threshold",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: FieldPm25, Operator: OperatorGreaterThan, Value: 50},
			},
			wantErr: nil,
		},
		{
			name:    "threshold event requires threshold details",
			notif:   Notification{URL: "https://example.com", Event: EventThreshold},
			wantErr: ErrMissingThreshold,
		},
		{
			name: "invalid threshold field",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: "unknown", Operator: OperatorGreaterThan, Value: 50},
			},
			wantErr: ErrInvalidField,
		},
		{
			name: "invalid threshold operator",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: FieldPm10, Operator: "!=", Value: 50},
			},
			wantErr: ErrInvalidOperator,
		},
		{
			name:    "invalid event",
			notif:   Notification{URL: "https://example.com", Event: "UNKNOWN"},
			wantErr: ErrInvalidEvent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.notif.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestNotification_Validate_ErrorCategories(t *testing.T) {
	tests := []struct {
		name     string
		notif    Notification
		category error
	}{
		{
			name:     "missing URL is incomplete",
			notif:    Notification{Event: EventRegister},
			category: ErrIncomplete,
		},
		{
			name:     "missing event is incomplete",
			notif:    Notification{URL: "https://example.com"},
			category: ErrIncomplete,
		},
		{
			name:     "invalid country code is invalid",
			notif:    Notification{URL: "https://example.com", Event: EventRegister, CountryISOCode: "123"},
			category: ErrInvalid,
		},
		{
			name:     "missing threshold is incomplete",
			notif:    Notification{URL: "https://example.com", Event: EventThreshold},
			category: ErrIncomplete,
		},
		{
			name:     "invalid event is invalid",
			notif:    Notification{URL: "https://example.com", Event: "UNKNOWN"},
			category: ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.notif.Validate()
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, tt.category) {
				t.Fatalf("expected error category %v, got %v", tt.category, err)
			}
		})
	}
}
