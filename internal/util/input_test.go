package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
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

func Test_isAsciiAlpha(t *testing.T) {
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
			assert.Equal(t, tt.want, isAsciiAlpha(tt.args), tt.message)
		})
	}
}
