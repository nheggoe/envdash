package util

// IsValidCountryCode determines if the input string is a
// valid ISO 3166-1 alpha-2 country code.
func IsValidCountryCode(str string) bool {
	return len(str) == 2 && ForAll([]rune(str), func(next rune) bool {
		return isAsciiAlpha(next)
	})
}

func isAsciiAlpha(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
