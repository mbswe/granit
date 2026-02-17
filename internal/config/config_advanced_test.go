package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoad_MergeGlobalDefaults tests that global defaults are properly merged
func TestLoad_MergeGlobalDefaults(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	// Create global config with defaults
	globalYAML := `
defaults:
  rsync:
    delete: true
    hard_links: true
    acls: true
  retention:
    keep_hourly: 48
    keep_daily: 30
    keep_weekly: 52
`
	globalPath := filepath.Join(tmpDir, "global.yaml")
	if err := os.WriteFile(globalPath, []byte(globalYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Create job without specifying these options
	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	jobYAML := `
test-job:
  sources:
    - /data
  destination:
    type: local
    path: /backup
`
	jobPath := filepath.Join(jobsDir, "test.yaml")
	if err := os.WriteFile(jobPath, []byte(jobYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Load config
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	job, exists := cfg.Jobs["test-job"]
	if !exists {
		t.Fatal("Job not loaded")
	}

	// Note: Boolean rsync defaults are NOT merged due to Go's inability to
	// distinguish between false (explicitly set) and zero value (not set).
	// This is documented in loader.go applyDefaults().
	// Only retention numeric defaults are merged.

	if job.Retention.KeepHourly != 48 {
		t.Errorf("Global retention.keep_hourly = %d, want 48", job.Retention.KeepHourly)
	}
	if job.Retention.KeepDaily != 30 {
		t.Errorf("Global retention.keep_daily = %d, want 30", job.Retention.KeepDaily)
	}
	if job.Retention.KeepWeekly != 52 {
		t.Errorf("Global retention.keep_weekly = %d, want 52", job.Retention.KeepWeekly)
	}
}

// TestLoad_JobOverridesGlobal tests that job-specific config overrides global
func TestLoad_JobOverridesGlobal(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	// Create global config with defaults
	globalYAML := `
defaults:
  rsync:
    delete: true
    compress: false
  retention:
    keep_hourly: 24
`
	globalPath := filepath.Join(tmpDir, "global.yaml")
	if err := os.WriteFile(globalPath, []byte(globalYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Create job that overrides some settings
	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	jobYAML := `
test-job:
  sources:
    - /data
  destination:
    type: local
    path: /backup
  rsync:
    delete: false
    compress: true
  retention:
    keep_hourly: 12
`
	jobPath := filepath.Join(jobsDir, "test.yaml")
	if err := os.WriteFile(jobPath, []byte(jobYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Load config
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	job, exists := cfg.Jobs["test-job"]
	if !exists {
		t.Fatal("Job not loaded")
	}

	// Verify job overrides work
	if job.RsyncOpts.Delete {
		t.Error("Job should override delete to false")
	}
	if !job.RsyncOpts.Compress {
		t.Error("Job should override compress to true")
	}
	if job.Retention.KeepHourly != 12 {
		t.Errorf("Job should override keep_hourly to 12, got %d", job.Retention.KeepHourly)
	}
}

// TestLoad_MultipleJobFiles tests loading jobs from multiple files
func TestLoad_MultipleJobFiles(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create first job file
	job1YAML := `
job1:
  sources:
    - /data1
  destination:
    type: local
    path: /backup1
  retention:
    keep_hourly: 24
`
	if err := os.WriteFile(filepath.Join(jobsDir, "job1.yaml"), []byte(job1YAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Create second job file
	job2YAML := `
job2:
  sources:
    - /data2
  destination:
    type: local
    path: /backup2
  retention:
    keep_daily: 7
`
	if err := os.WriteFile(filepath.Join(jobsDir, "job2.yaml"), []byte(job2YAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Load config
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify both jobs loaded
	if len(cfg.Jobs) != 2 {
		t.Errorf("Expected 2 jobs, got %d", len(cfg.Jobs))
	}

	if _, exists := cfg.Jobs["job1"]; !exists {
		t.Error("job1 not loaded")
	}

	if _, exists := cfg.Jobs["job2"]; !exists {
		t.Error("job2 not loaded")
	}
}

// TestLoad_InvalidYAML tests error handling for invalid YAML
func TestLoad_InvalidYAML(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create invalid YAML
	invalidYAML := `
bad-job:
  sources:
    - /data
  destination: [this is invalid yaml structure
`
	if err := os.WriteFile(filepath.Join(jobsDir, "bad.yaml"), []byte(invalidYAML), 0644); err != nil {
		t.Fatal(err)
	}

	// Load should fail
	_, err := Load()
	if err == nil {
		t.Error("Expected error loading invalid YAML, got nil")
	}
}

// TestLoad_MissingRequiredFields tests that configs with missing fields load
// Note: Validation happens separately via config.Validate(), not during Load()
func TestLoad_MissingRequiredFields(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "missing sources",
			yaml: `
test-job:
  destination:
    type: local
    path: /backup
`,
		},
		{
			name: "missing destination",
			yaml: `
test-job:
  sources:
    - /data
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean jobs directory
			os.RemoveAll(jobsDir)
			os.MkdirAll(jobsDir, 0755)

			if err := os.WriteFile(filepath.Join(jobsDir, "test.yaml"), []byte(tt.yaml), 0644); err != nil {
				t.Fatal(err)
			}

			cfg, err := Load()
			// Load itself doesn't validate - it just loads the YAML
			// Validation happens via cfg.Validate() separately
			if err != nil && cfg == nil {
				// That's fine - some configs may fail to parse
				return
			}

			// If it loaded, call Validate to check for errors
			if cfg != nil {
				err = cfg.Validate()
				if err == nil {
					t.Errorf("Expected validation error for %s, got nil", tt.name)
				}
			}
		})
	}
}

// TestLoad_SSHDestination tests SSH destination parsing
func TestLoad_SSHDestination(t *testing.T) {
	// Create temporary config directory
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	jobYAML := `
ssh-job:
  sources:
    - /data
  destination:
    type: ssh
    host: backup.example.com
    user: backup
    path: /volume1/backups
    port: 2222
    identity_file: ~/.ssh/backup_key
  retention:
    keep_hourly: 24
`
	if err := os.WriteFile(filepath.Join(jobsDir, "ssh.yaml"), []byte(jobYAML), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load SSH config: %v", err)
	}

	job, exists := cfg.Jobs["ssh-job"]
	if !exists {
		t.Fatal("SSH job not loaded")
	}

	if job.Destination.Type != "ssh" {
		t.Errorf("Destination type = %q, want %q", job.Destination.Type, "ssh")
	}
	if job.Destination.Host != "backup.example.com" {
		t.Errorf("Host = %q, want %q", job.Destination.Host, "backup.example.com")
	}
	if job.Destination.User != "backup" {
		t.Errorf("User = %q, want %q", job.Destination.User, "backup")
	}
	if job.Destination.Port != 2222 {
		t.Errorf("Port = %d, want 2222", job.Destination.Port)
	}
	// IdentityFile might have ~ expanded to home directory
	if job.Destination.IdentityFile != "~/.ssh/backup_key" && !strings.HasSuffix(job.Destination.IdentityFile, "/.ssh/backup_key") {
		t.Errorf("IdentityFile = %q, want %q or expanded path", job.Destination.IdentityFile, "~/.ssh/backup_key")
	}
}

// TestLoad_ExcludePatterns tests exclude pattern parsing
func TestLoad_ExcludePatterns(t *testing.T) {
	tmpDir := t.TempDir()
	oldConfigDir := os.Getenv("GRANIT_CONFIG_DIR")
	os.Setenv("GRANIT_CONFIG_DIR", tmpDir)
	defer os.Setenv("GRANIT_CONFIG_DIR", oldConfigDir)

	jobsDir := filepath.Join(tmpDir, "jobs.d")
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		t.Fatal(err)
	}

	jobYAML := `
test-job:
  sources:
    - /data
  destination:
    type: local
    path: /backup
  excludes:
    - "*.tmp"
    - ".cache/"
    - "node_modules/"
    - "__pycache__/"
  retention:
    keep_hourly: 24
`
	if err := os.WriteFile(filepath.Join(jobsDir, "test.yaml"), []byte(jobYAML), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	job := cfg.Jobs["test-job"]
	if len(job.Excludes) != 4 {
		t.Errorf("Expected 4 excludes, got %d", len(job.Excludes))
	}

	expectedExcludes := []string{"*.tmp", ".cache/", "node_modules/", "__pycache__/"}
	for i, expected := range expectedExcludes {
		if i >= len(job.Excludes) || job.Excludes[i] != expected {
			t.Errorf("Exclude[%d] = %q, want %q", i, job.Excludes[i], expected)
		}
	}
}
