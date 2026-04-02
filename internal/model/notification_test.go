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
		wantErr bool
		wantMsg string
	}{
		{
			name:  "valid notification",
			notif: valid,
		},
		{
			name:    "missing URL",
			notif:   Notification{Event: EventRegister},
			wantErr: true,
			wantMsg: "missing URL",
		},
		{
			name:    "missing event",
			notif:   Notification{URL: "https://example.com"},
			wantErr: true,
			wantMsg: "missing event",
		},
		{
			name:    "invalid country code",
			notif:   Notification{URL: "https://example.com", Event: EventRegister, CountryISOCode: "123"},
			wantErr: true,
		},
		{
			name: "valid threshold",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: FieldPm25, Operator: OperatorGreaterThan, Value: 50},
			},
		},
		{
			name:    "threshold event requires threshold details",
			notif:   Notification{URL: "https://example.com", Event: EventThreshold},
			wantErr: true,
			wantMsg: "missing threshold",
		},
		{
			name: "invalid threshold field",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: "unknown", Operator: OperatorGreaterThan, Value: 50},
			},
			wantErr: true,
		},
		{
			name: "invalid threshold operator",
			notif: Notification{
				URL: "https://example.com", Event: EventThreshold,
				Threshold: &Threshold{Field: FieldPm10, Operator: "!=", Value: 50},
			},
			wantErr: true,
		},
		{
			name:    "invalid event",
			notif:   Notification{URL: "https://example.com", Event: "UNKNOWN"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.notif.Validate()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if _, ok := errors.AsType[*ErrInvalidNotification](err); !ok {
				t.Fatalf("expected *ErrInvalidNotification, got %T: %v", err, err)
			}
			if tt.wantMsg != "" && err.Error() != tt.wantMsg {
				t.Fatalf("expected message %q, got %q", tt.wantMsg, err.Error())
			}
		})
	}
}
