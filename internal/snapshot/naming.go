// Package snapshot provides utilities for snapshot naming and timestamp handling.
package snapshot

import (
	"fmt"
	"time"
)

// GenerateName creates a snapshot name with the current timestamp.
// Format: YYYY-MM-DD_HHMMSS
func GenerateName() string {
	return time.Now().Format("2006-01-02_150405")
}

// GenerateNameAt creates a snapshot name with a specific timestamp.
// Format: YYYY-MM-DD_HHMMSS
func GenerateNameAt(t time.Time) string {
	return t.Format("2006-01-02_150405")
}

// ParseName parses a snapshot name into a timestamp.
// Expected format: YYYY-MM-DD_HHMMSS
func ParseName(name string) (time.Time, error) {
	t, err := time.Parse("2006-01-02_150405", name)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid snapshot name format: %w", err)
	}
	return t, nil
}

// IsValidName checks if a snapshot name has the correct format.
func IsValidName(name string) bool {
	_, err := ParseName(name)
	return err == nil
}

// MakeIncompleteName adds the .incomplete suffix to a snapshot name.
func MakeIncompleteName(name string) string {
	return name + ".incomplete"
}

// IsIncompleteName checks if a snapshot name has the .incomplete suffix.
func IsIncompleteName(name string) bool {
	const suffix = ".incomplete"
	return len(name) >= len(suffix) && name[len(name)-len(suffix):] == suffix
}

// StripIncompleteSuffix removes the .incomplete suffix if present.
func StripIncompleteSuffix(name string) string {
	const suffix = ".incomplete"
	if IsIncompleteName(name) {
		return name[:len(name)-len(suffix)]
	}
	return name
}
