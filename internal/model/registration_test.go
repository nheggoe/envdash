package model

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegistrationPatchExplicitEmptyValues(t *testing.T) {
	const input = `{"country":"","features":{"temperature":false,"targetCurrencies":[]}}`
	var patch RegistrationPatch
	require.NoError(t, json.Unmarshal([]byte(input), &patch))
	require.Equal(t, map[string]any{
		"country":                   "",
		"features.temperature":      false,
		"features.targetCurrencies": []string{},
	}, patch.ToFields())

	data, err := json.Marshal(patch)
	require.NoError(t, err)
	require.Equal(t, input, string(data))
}

func TestRegistrationPatch_ToFields(t *testing.T) {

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
			patch:     RegistrationPatch{Country: new("Norway")},
			wantKeys:  []string{"country"},
			wantCount: 1,
		},
		{
			name:      "isoCode only",
			patch:     RegistrationPatch{IsoCode: new("NO")},
			wantKeys:  []string{"isoCode"},
			wantCount: 1,
		},
		{
			name:      "single feature expands to dot path",
			patch:     RegistrationPatch{Features: &FeaturesPatch{Temperature: new(true)}},
			wantKeys:  []string{"features.temperature"},
			wantCount: 1,
		},
		{
			name:      "multiple features expand to individual dot paths",
			patch:     RegistrationPatch{Features: &FeaturesPatch{Temperature: new(true), AirQuality: new(false)}},
			wantKeys:  []string{"features.temperature", "features.airQuality"},
			wantCount: 2,
		},
		{
			name:      "empty features patch produces no fields",
			patch:     RegistrationPatch{Features: &FeaturesPatch{}},
			wantKeys:  nil,
			wantCount: 0,
		},
		{
			name: "all fields",
			patch: RegistrationPatch{
				Country: new("Norway"),
				IsoCode: new("NO"),
				Features: &FeaturesPatch{
					Temperature: new(true),
					Capital:     new(false),
				},
			},
			wantKeys:  []string{"country", "isoCode", "features.temperature", "features.capital"},
			wantCount: 4,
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
