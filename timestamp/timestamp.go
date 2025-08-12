package timestamp

import (
	"time"
)

// Format returns a formatted timestamp string (RFC3339)
func Format(t time.Time) string {
	return t.Format(time.RFC3339)
}

// Parse parses a RFC3339 timestamp string to time.Time
func Parse(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
