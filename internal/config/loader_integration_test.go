package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJobFile(t *testing.T) {
	// Create a temporary directory for test configs
	tmpDir := t.TempDir()

	// Create a test job file
	jobFile := filepath.Join(tmpDir, "test.yaml")
	jobContent := `test-job:
  sources:
    - /home/user/data
  destination:
    type: local
    path: /backup/path
  retention:
    keep_hourly: 24
    keep_daily: 7
`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{}
	jobs, err := loadJobFile(jobFile, defaults)
	if err != nil {
		t.Fatalf("loadJobFile() error = %v", err)
	}

	if len(jobs) != 1 {
		t.Fatalf("loadJobFile() returned %d jobs, want 1", len(jobs))
	}

	job, exists := jobs["test-job"]
	if !exists {
		t.Fatal("loadJobFile() did not return job named 'test-job'")
	}

	if job.Name != "test-job" {
		t.Errorf("job.Name = %q, want %q", job.Name, "test-job")
	}

	if len(job.Sources) != 1 {
		t.Fatalf("job.Sources has %d elements, want 1", len(job.Sources))
	}

	if job.Sources[0] != "/home/user/data" {
		t.Errorf("job.Sources[0] = %q, want %q", job.Sources[0], "/home/user/data")
	}

	if job.Destination.Type != "local" {
		t.Errorf("job.Destination.Type = %q, want %q", job.Destination.Type, "local")
	}

	if job.Destination.Path != "/backup/path" {
		t.Errorf("job.Destination.Path = %q, want %q", job.Destination.Path, "/backup/path")
	}

	if job.Retention.KeepHourly != 24 {
		t.Errorf("job.Retention.KeepHourly = %d, want 24", job.Retention.KeepHourly)
	}

	if job.Retention.KeepDaily != 7 {
		t.Errorf("job.Retention.KeepDaily = %d, want 7", job.Retention.KeepDaily)
	}
}

func TestLoadJobFileWithDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	jobFile := filepath.Join(tmpDir, "test.yaml")

	// Job without retention specified
	jobContent := `minimal-job:
  sources:
    - /data
  destination:
    type: local
    path: /backup
`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{
		Retention: Retention{
			KeepHourly: 12,
			KeepDaily:  5,
			KeepWeekly: 2,
		},
	}

	jobs, err := loadJobFile(jobFile, defaults)
	if err != nil {
		t.Fatalf("loadJobFile() error = %v", err)
	}

	job := jobs["minimal-job"]

	// Should inherit from defaults
	if job.Retention.KeepHourly != 12 {
		t.Errorf("job.Retention.KeepHourly = %d, want 12 (from defaults)", job.Retention.KeepHourly)
	}

	if job.Retention.KeepDaily != 5 {
		t.Errorf("job.Retention.KeepDaily = %d, want 5 (from defaults)", job.Retention.KeepDaily)
	}

	if job.Retention.KeepWeekly != 2 {
		t.Errorf("job.Retention.KeepWeekly = %d, want 2 (from defaults)", job.Retention.KeepWeekly)
	}
}

func TestLoadJobFileMultipleJobs(t *testing.T) {
	tmpDir := t.TempDir()
	jobFile := filepath.Join(tmpDir, "multi.yaml")

	jobContent := `job-one:
  sources:
    - /data1
  destination:
    type: local
    path: /backup1
  retention:
    keep_hourly: 10

job-two:
  sources:
    - /data2
  destination:
    type: ssh
    user: backup
    host: nas.local
    path: /backup2
  retention:
    keep_hourly: 20
`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{}
	jobs, err := loadJobFile(jobFile, defaults)
	if err != nil {
		t.Fatalf("loadJobFile() error = %v", err)
	}

	if len(jobs) != 2 {
		t.Fatalf("loadJobFile() returned %d jobs, want 2", len(jobs))
	}

	if _, exists := jobs["job-one"]; !exists {
		t.Error("job-one not found")
	}

	if _, exists := jobs["job-two"]; !exists {
		t.Error("job-two not found")
	}

	if jobs["job-one"].Retention.KeepHourly != 10 {
		t.Errorf("job-one KeepHourly = %d, want 10", jobs["job-one"].Retention.KeepHourly)
	}

	if jobs["job-two"].Destination.Type != "ssh" {
		t.Errorf("job-two type = %q, want ssh", jobs["job-two"].Destination.Type)
	}
}

func TestLoadJobFileWithExcludes(t *testing.T) {
	tmpDir := t.TempDir()
	jobFile := filepath.Join(tmpDir, "excludes.yaml")

	jobContent := `backup-job:
  sources:
    - /data
  destination:
    type: local
    path: /backup
  excludes:
    - "*.tmp"
    - ".cache/"
    - "node_modules/"
  retention:
    keep_hourly: 24
`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{}
	jobs, err := loadJobFile(jobFile, defaults)
	if err != nil {
		t.Fatalf("loadJobFile() error = %v", err)
	}

	job := jobs["backup-job"]

	if len(job.Excludes) != 3 {
		t.Fatalf("job.Excludes has %d elements, want 3", len(job.Excludes))
	}

	expectedExcludes := []string{"*.tmp", ".cache/", "node_modules/"}
	for i, expected := range expectedExcludes {
		if job.Excludes[i] != expected {
			t.Errorf("job.Excludes[%d] = %q, want %q", i, job.Excludes[i], expected)
		}
	}
}

func TestLoadJobFileInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	jobFile := filepath.Join(tmpDir, "invalid.yaml")

	// Invalid YAML
	jobContent := `invalid yaml content [[[`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{}
	_, err := loadJobFile(jobFile, defaults)
	if err == nil {
		t.Error("loadJobFile() should return error for invalid YAML")
	}
}

func TestLoadJobFileEmptyJob(t *testing.T) {
	tmpDir := t.TempDir()
	jobFile := filepath.Join(tmpDir, "empty.yaml")

	jobContent := `empty-job:`

	if err := os.WriteFile(jobFile, []byte(jobContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults := GlobalDefaults{}
	_, err := loadJobFile(jobFile, defaults)
	if err == nil {
		t.Error("loadJobFile() should return error for empty job")
	}
}

func TestLoadGlobalDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	globalFile := filepath.Join(tmpDir, "global.yaml")

	content := `defaults:
  retention:
    keep_hourly: 48
    keep_daily: 14
    keep_weekly: 8
  rsync:
    delete: true
    hard_links: true
`

	if err := os.WriteFile(globalFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	defaults, err := loadGlobalDefaults(globalFile)
	if err != nil {
		t.Fatalf("loadGlobalDefaults() error = %v", err)
	}

	if defaults.Retention.KeepHourly != 48 {
		t.Errorf("KeepHourly = %d, want 48", defaults.Retention.KeepHourly)
	}

	if defaults.Retention.KeepDaily != 14 {
		t.Errorf("KeepDaily = %d, want 14", defaults.Retention.KeepDaily)
	}

	if defaults.Retention.KeepWeekly != 8 {
		t.Errorf("KeepWeekly = %d, want 8", defaults.Retention.KeepWeekly)
	}

	if !defaults.RsyncOpts.Delete {
		t.Error("Delete should be true")
	}

	if !defaults.RsyncOpts.HardLinks {
		t.Error("HardLinks should be true")
	}
}

func TestApplyDefaults(t *testing.T) {
	defaults := GlobalDefaults{
		Retention: Retention{
			KeepHourly: 24,
			KeepDaily:  7,
			KeepWeekly: 4,
		},
	}

	tests := []struct {
		name     string
		job      *Job
		expected Retention
	}{
		{
			name: "no retention set - use all defaults",
			job: &Job{
				Retention: Retention{},
			},
			expected: Retention{
				KeepHourly: 24,
				KeepDaily:  7,
				KeepWeekly: 4,
			},
		},
		{
			name: "partial retention set - merge with defaults",
			job: &Job{
				Retention: Retention{
					KeepHourly: 12, // Override
					// KeepDaily and KeepWeekly should come from defaults
				},
			},
			expected: Retention{
				KeepHourly: 12, // Keep job's value
				KeepDaily:  7,  // From defaults
				KeepWeekly: 4,  // From defaults
			},
		},
		{
			name: "all retention set - keep job values",
			job: &Job{
				Retention: Retention{
					KeepHourly: 10,
					KeepDaily:  5,
					KeepWeekly: 2,
				},
			},
			expected: Retention{
				KeepHourly: 10,
				KeepDaily:  5,
				KeepWeekly: 2,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			applyDefaults(tt.job, defaults)

			if tt.job.Retention.KeepHourly != tt.expected.KeepHourly {
				t.Errorf("KeepHourly = %d, want %d", tt.job.Retention.KeepHourly, tt.expected.KeepHourly)
			}
			if tt.job.Retention.KeepDaily != tt.expected.KeepDaily {
				t.Errorf("KeepDaily = %d, want %d", tt.job.Retention.KeepDaily, tt.expected.KeepDaily)
			}
			if tt.job.Retention.KeepWeekly != tt.expected.KeepWeekly {
				t.Errorf("KeepWeekly = %d, want %d", tt.job.Retention.KeepWeekly, tt.expected.KeepWeekly)
			}
		})
	}
}

func TestExpandJobPaths(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		name    string
		job     *Job
		wantErr bool
	}{
		{
			name: "absolute paths - no error",
			job: &Job{
				Sources: []string{"/home/user/data", "/var/data"},
				Destination: Destination{
					Path: "/backup/path",
				},
			},
			wantErr: false,
		},
		{
			name: "tilde in sources - expands correctly",
			job: &Job{
				Sources: []string{"~/Documents"},
				Destination: Destination{
					Path: "/backup/path",
				},
			},
			wantErr: false,
		},
		{
			name: "tilde in destination - expands correctly",
			job: &Job{
				Sources: []string{"/data"},
				Destination: Destination{
					Path: "~/backups",
				},
			},
			wantErr: false,
		},
		{
			name: "relative source path - error",
			job: &Job{
				Sources: []string{"relative/path"},
				Destination: Destination{
					Path: "/backup",
				},
			},
			wantErr: true,
		},
		{
			name: "relative destination path - error",
			job: &Job{
				Sources: []string{"/data"},
				Destination: Destination{
					Path: "relative/path",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := expandJobPaths(tt.job)

			if (err != nil) != tt.wantErr {
				t.Errorf("expandJobPaths() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err == nil {
				// Verify tilde was expanded
				for _, src := range tt.job.Sources {
					if src[0:1] == "~" {
						t.Errorf("Source path still contains tilde: %s", src)
					}
				}

				if tt.job.Destination.Path[0:1] == "~" {
					t.Errorf("Destination path still contains tilde: %s", tt.job.Destination.Path)
				}

				// Verify paths starting with ~/ were expanded to home
				if tt.name == "tilde in sources - expands correctly" {
					expected := filepath.Join(home, "Documents")
					if tt.job.Sources[0] != expected {
						t.Errorf("Source path = %s, want %s", tt.job.Sources[0], expected)
					}
				}
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Jobs: map[string]*Job{
					"test": {
						Name:    "test",
						Sources: []string{"/data"},
						Destination: Destination{
							Type: "local",
							Path: "/backup",
						},
						Retention: Retention{
							KeepHourly: 24,
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
		},
		{
			name: "no jobs",
			config: &Config{
				Jobs: map[string]*Job{},
			},
			wantErr: true,
		},
		{
			name: "invalid job",
			config: &Config{
				Jobs: map[string]*Job{
					"bad": {
						Name: "bad",
						// Missing required fields
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
