package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPath(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "tilde alone",
			input:    "~",
			expected: home,
		},
		{
			name:     "tilde with path",
			input:    "~/Documents",
			expected: filepath.Join(home, "Documents"),
		},
		{
			name:     "absolute path",
			input:    "/usr/local/bin",
			expected: "/usr/local/bin",
		},
		{
			name:     "relative path",
			input:    "relative/path",
			expected: "relative/path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := expandPath(tt.input)
			if result != tt.expected {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidateDestination(t *testing.T) {
	tests := []struct {
		name    string
		dest    Destination
		wantErr bool
	}{
		{
			name: "valid local destination",
			dest: Destination{
				Type: "local",
				Path: "/backup/path",
			},
			wantErr: false,
		},
		{
			name: "valid ssh destination",
			dest: Destination{
				Type: "ssh",
				User: "backup",
				Host: "nas.local",
				Path: "/volume1/backups",
			},
			wantErr: false,
		},
		{
			name: "missing type",
			dest: Destination{
				Path: "/backup/path",
			},
			wantErr: true,
		},
		{
			name: "invalid type",
			dest: Destination{
				Type: "ftp",
				Path: "/backup/path",
			},
			wantErr: true,
		},
		{
			name: "missing path",
			dest: Destination{
				Type: "local",
			},
			wantErr: true,
		},
		{
			name: "relative path",
			dest: Destination{
				Type: "local",
				Path: "relative/path",
			},
			wantErr: true,
		},
		{
			name: "ssh missing user",
			dest: Destination{
				Type: "ssh",
				Host: "nas.local",
				Path: "/backup/path",
			},
			wantErr: true,
		},
		{
			name: "ssh missing host",
			dest: Destination{
				Type: "ssh",
				User: "backup",
				Path: "/backup/path",
			},
			wantErr: true,
		},
		{
			name: "ssh invalid port",
			dest: Destination{
				Type: "ssh",
				User: "backup",
				Host: "nas.local",
				Path: "/backup/path",
				Port: 99999,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDestination(&tt.dest)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateDestination() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRetention(t *testing.T) {
	tests := []struct {
		name    string
		ret     Retention
		wantErr bool
	}{
		{
			name: "valid retention",
			ret: Retention{
				KeepHourly: 24,
				KeepDaily:  7,
				KeepWeekly: 4,
			},
			wantErr: false,
		},
		{
			name: "only hourly",
			ret: Retention{
				KeepHourly: 12,
			},
			wantErr: false,
		},
		{
			name: "negative hourly",
			ret: Retention{
				KeepHourly: -1,
				KeepDaily:  7,
			},
			wantErr: true,
		},
		{
			name: "negative daily",
			ret: Retention{
				KeepHourly: 24,
				KeepDaily:  -1,
			},
			wantErr: true,
		},
		{
			name: "negative weekly",
			ret: Retention{
				KeepHourly: 24,
				KeepWeekly: -1,
			},
			wantErr: true,
		},
		{
			name:    "all zero",
			ret:     Retention{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRetention(&tt.ret)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateRetention() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateJob(t *testing.T) {
	tests := []struct {
		name    string
		job     Job
		wantErr bool
	}{
		{
			name: "valid job",
			job: Job{
				Name:    "test-job",
				Sources: []string{"/home/user/data"},
				Destination: Destination{
					Type: "local",
					Path: "/backup/path",
				},
				Retention: Retention{
					KeepHourly: 24,
				},
			},
			wantErr: false,
		},
		{
			name: "no sources",
			job: Job{
				Name: "test-job",
				Destination: Destination{
					Type: "local",
					Path: "/backup/path",
				},
				Retention: Retention{
					KeepHourly: 24,
				},
			},
			wantErr: true,
		},
		{
			name: "empty source",
			job: Job{
				Name:    "test-job",
				Sources: []string{""},
				Destination: Destination{
					Type: "local",
					Path: "/backup/path",
				},
				Retention: Retention{
					KeepHourly: 24,
				},
			},
			wantErr: true,
		},
		{
			name: "relative source path",
			job: Job{
				Name:    "test-job",
				Sources: []string{"relative/path"},
				Destination: Destination{
					Type: "local",
					Path: "/backup/path",
				},
				Retention: Retention{
					KeepHourly: 24,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJob(&tt.job)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateJob() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
