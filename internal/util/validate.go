package util

import "fmt"

// IsValidCountryCode determines if the input string is a
// valid ISO 3166-1 alpha-2 country code.
func IsValidCountryCode(str string) bool {
	return len(str) == 2 && ForAll([]rune(str), isAsciiAlpha)
}

func isAsciiAlpha(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// MustNotNil returns a function that panics if the provided value is nil, including the source and name in the message.
func MustNotNil(source string) func(name string, val any) {
	return func(name string, val any) {
		if val == nil {
			panic(fmt.Sprintf("%s: %s cannot be nil", source, name))
		}
	}
}
