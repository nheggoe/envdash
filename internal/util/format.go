package util

import "time"

const timeFormat = "20060102 15:04" // YYYYMMDD HH:MM see https://pkg.go.dev/time#Time.Format

// FormatTime formats a time.Time object into a string using a predefined layout
// "20060102 15:04".
func FormatTime(time time.Time) string {
	return time.Format(timeFormat)
}
