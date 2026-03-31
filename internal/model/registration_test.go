package model

import (
	"testing"
)

func TestRegistrationPatch_ToFields(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		patch     RegistrationPatch
		wantKeys  []string
		wantCount int
	}{
		{
			name:      "empty patch",
			patch:     RegistrationPatch{},
			wantKeys:  nil,
			wantCount: 0,
		},
		{
			name:      "country only",
			patch:     RegistrationPatch{Country: strPtr("Norway")},
			wantKeys:  []string{"country"},
			wantCount: 1,
		},
		{
			name:      "isoCode only",
			patch:     RegistrationPatch{IsoCode: strPtr("NO")},
			wantKeys:  []string{"isoCode"},
			wantCount: 1,
		},
		{
			name:      "features only",
			patch:     RegistrationPatch{Features: &Features{Temperature: true}},
			wantKeys:  []string{"features"},
			wantCount: 1,
		},
		{
			name:      "all fields",
			patch:     RegistrationPatch{Country: strPtr("Norway"), IsoCode: strPtr("NO"), Features: &Features{}},
			wantKeys:  []string{"country", "isoCode", "features"},
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := tt.patch.ToFields()
			if len(fields) != tt.wantCount {
				t.Fatalf("expected %d fields, got %d", tt.wantCount, len(fields))
			}
			for _, key := range tt.wantKeys {
				if _, ok := fields[key]; !ok {
					t.Errorf("expected key %q in fields", key)
				}
			}
		})
	}
}
