package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsValidCountryCode(t *testing.T) {
	tests := []struct {
		message string
		args    string
		want    bool
	}{
		{`"nok" is not a valid country code`, "nok", false},
		{`"no" is a valid country code`, "no", true},
		{`"RS" is a valid country code`, "RS", true},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			assert.Equal(t, tt.want, IsValidCountryCode(tt.args), tt.message)
		})
	}
}

func Test_isASCIIAlpha(t *testing.T) {
	tests := []struct {
		message string
		args    rune
		want    bool
	}{
		{`' ' is not a valid ASCII alpha`, ' ', false},
		{`'-' is not a valid ASCII alpha`, '-', false},
		{`'+' is not a valid ASCII alpha`, '+', false},
		{`'a' is a valid ASCII alpha`, 'a', true},
		{`'z' is a valid ASCII alpha`, 'z', true},
		{`'A' is a valid ASCII alpha`, 'A', true},
		{`'Z' is a valid ASCII alpha`, 'Z', true},
		{`'x' is a valid ASCII alpha`, 'x', true},
		{`'B' is a valid ASCII alpha`, 'B', true},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			assert.Equal(t, tt.want, isASCIIAlpha(tt.args), tt.message)
		})
	}
}

func TestMustNotNil(t *testing.T) {
	type args struct {
		source string
		name   string
		val    any
	}
	tests := []struct {
		name            string
		args            args
		shouldPanic     bool
		expectedMessage string
	}{
		{
			name: "nil should panic",
			args: args{
				source: "service",
				name:   "db",
				val:    nil,
			},
			shouldPanic:     true,
			expectedMessage: "service: db cannot be nil",
		},
		{
			name:        "not nil should not panic",
			args:        args{"service", "db", ""},
			shouldPanic: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := MustNotNil(tt.args.source)
			if tt.shouldPanic {
				require.PanicsWithValue(t, tt.expectedMessage, func() {
					check(tt.args.name, tt.args.val)
				})
			} else {
				require.NotPanics(t, func() {
					check(tt.args.name, tt.args.val)
				})
			}
		})
	}
}
