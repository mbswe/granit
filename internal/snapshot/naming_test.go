package snapshot

import (
	"testing"
	"time"
)

func TestGenerateName(t *testing.T) {
	name := GenerateName()

	if len(name) != 17 {
		t.Errorf("GenerateName() length = %d, want 17", len(name))
	}

	// Verify format by parsing it back
	if !IsValidName(name) {
		t.Errorf("GenerateName() produced invalid name: %s", name)
	}
}

func TestGenerateNameAt(t *testing.T) {
	testTime := time.Date(2026, 2, 17, 14, 30, 45, 0, time.UTC)
	name := GenerateNameAt(testTime)

	expected := "2026-02-17_143045"
	if name != expected {
		t.Errorf("GenerateNameAt() = %s, want %s", name, expected)
	}
}

func TestParseName(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth time.Month
		wantDay   int
		wantHour  int
		wantMin   int
		wantSec   int
		wantErr   bool
	}{
		{
			name:      "valid snapshot",
			input:     "2026-02-17_143045",
			wantYear:  2026,
			wantMonth: time.February,
			wantDay:   17,
			wantHour:  14,
			wantMin:   30,
			wantSec:   45,
			wantErr:   false,
		},
		{
			name:      "midnight",
			input:     "2026-01-01_000000",
			wantYear:  2026,
			wantMonth: time.January,
			wantDay:   1,
			wantHour:  0,
			wantMin:   0,
			wantSec:   0,
			wantErr:   false,
		},
		{
			name:      "end of day",
			input:     "2025-12-31_235959",
			wantYear:  2025,
			wantMonth: time.December,
			wantDay:   31,
			wantHour:  23,
			wantMin:   59,
			wantSec:   59,
			wantErr:   false,
		},
		{
			name:    "invalid format",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "wrong separator",
			input:   "2026/02/17_143045",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseName(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseName() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if parsed.Year() != tt.wantYear {
					t.Errorf("Year = %d, want %d", parsed.Year(), tt.wantYear)
				}
				if parsed.Month() != tt.wantMonth {
					t.Errorf("Month = %v, want %v", parsed.Month(), tt.wantMonth)
				}
				if parsed.Day() != tt.wantDay {
					t.Errorf("Day = %d, want %d", parsed.Day(), tt.wantDay)
				}
				if parsed.Hour() != tt.wantHour {
					t.Errorf("Hour = %d, want %d", parsed.Hour(), tt.wantHour)
				}
				if parsed.Minute() != tt.wantMin {
					t.Errorf("Minute = %d, want %d", parsed.Minute(), tt.wantMin)
				}
				if parsed.Second() != tt.wantSec {
					t.Errorf("Second = %d, want %d", parsed.Second(), tt.wantSec)
				}
			}
		})
	}
}

func TestIsValidName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid", "2026-02-17_143045", true},
		{"valid midnight", "2026-01-01_000000", true},
		{"invalid format", "invalid", false},
		{"wrong separator", "2026/02/17_143045", false},
		{"missing time", "2026-02-17", false},
		{"incomplete", "2026-02-17_14", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidName(tt.input)
			if got != tt.want {
				t.Errorf("IsValidName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestMakeIncompleteName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2026-02-17_143045", "2026-02-17_143045.incomplete"},
		{"test", "test.incomplete"},
		{"", ".incomplete"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := MakeIncompleteName(tt.input)
			if got != tt.expected {
				t.Errorf("MakeIncompleteName(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestIsIncompleteName(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"2026-02-17_143045.incomplete", true},
		{"test.incomplete", true},
		{"2026-02-17_143045", false},
		{"test", false},
		{"incomplete", false},
		{".incomplete", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := IsIncompleteName(tt.input)
			if got != tt.want {
				t.Errorf("IsIncompleteName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestStripIncompleteSuffix(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2026-02-17_143045.incomplete", "2026-02-17_143045"},
		{"test.incomplete", "test"},
		{"2026-02-17_143045", "2026-02-17_143045"},
		{"test", "test"},
		{".incomplete", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := StripIncompleteSuffix(tt.input)
			if got != tt.expected {
				t.Errorf("StripIncompleteSuffix(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	// Test that generate -> parse -> generate produces same result
	originalTime := time.Date(2026, 2, 17, 14, 30, 45, 0, time.UTC)
	name := GenerateNameAt(originalTime)

	parsed, err := ParseName(name)
	if err != nil {
		t.Fatalf("ParseName() error = %v", err)
	}

	regenerated := GenerateNameAt(parsed)
	if regenerated != name {
		t.Errorf("Round trip failed: %s -> %v -> %s", name, parsed, regenerated)
	}
}

func TestIncompleteRoundTrip(t *testing.T) {
	// Test incomplete suffix handling
	name := "2026-02-17_143045"
	incomplete := MakeIncompleteName(name)

	if !IsIncompleteName(incomplete) {
		t.Error("MakeIncompleteName() result should be incomplete")
	}

	stripped := StripIncompleteSuffix(incomplete)
	if stripped != name {
		t.Errorf("StripIncompleteSuffix() = %q, want %q", stripped, name)
	}

	// Stripping non-incomplete should return original
	stripped2 := StripIncompleteSuffix(name)
	if stripped2 != name {
		t.Errorf("StripIncompleteSuffix() on non-incomplete = %q, want %q", stripped2, name)
	}
}
