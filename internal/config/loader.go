// Package config handles loading and parsing YAML configuration files.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// GlobalDefaults represents optional global defaults for jobs.
type GlobalDefaults struct {
	Retention Retention    `yaml:"retention,omitempty"`
	RsyncOpts RsyncOptions `yaml:"rsync,omitempty"`
}

// globalConfig is used for parsing the global.yaml file.
type globalConfig struct {
	Defaults GlobalDefaults `yaml:"defaults"`
}

// Load discovers and loads configuration from global and job-specific files.
// Returns the merged configuration or an error.
func Load() (*Config, error) {
	configDir := getConfigDir()

	// Load global defaults if they exist
	var defaults GlobalDefaults
	globalPath := filepath.Join(configDir, "global.yaml")
	if _, err := os.Stat(globalPath); err == nil {
		defaults, err = loadGlobalDefaults(globalPath)
		if err != nil {
			return nil, fmt.Errorf("loading global config: %w", err)
		}
	}

	// Load all job configs from jobs.d/
	jobsDir := filepath.Join(configDir, "jobs.d")
	jobs, err := loadJobConfigs(jobsDir, defaults)
	if err != nil {
		return nil, fmt.Errorf("loading job configs: %w", err)
	}

	if len(jobs) == 0 {
		return nil, fmt.Errorf("no jobs configured in %s", jobsDir)
	}

	return &Config{Jobs: jobs}, nil
}

// getConfigDir returns the granit config directory, expanding ~ if needed.
// GetConfigDir returns the configuration directory path.
// It checks GRANIT_CONFIG_DIR environment variable, otherwise uses ~/.config/granit.
func GetConfigDir() string {
	dir := os.Getenv("GRANIT_CONFIG_DIR")
	if dir == "" {
		dir = "~/.config/granit"
	}
	return expandPath(dir)
}

// getConfigDir is a convenience wrapper for GetConfigDir.
func getConfigDir() string {
	return GetConfigDir()
}

// loadGlobalDefaults loads the global defaults from global.yaml.
func loadGlobalDefaults(path string) (GlobalDefaults, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return GlobalDefaults{}, fmt.Errorf("reading %s: %w", path, err)
	}

	var gc globalConfig
	if err := yaml.Unmarshal(data, &gc); err != nil {
		return GlobalDefaults{}, fmt.Errorf("parsing %s: %w", path, err)
	}

	return gc.Defaults, nil
}

// loadJobConfigs loads all job configs from the jobs.d directory.
func loadJobConfigs(jobsDir string, defaults GlobalDefaults) (map[string]*Job, error) {
	// Check if directory exists
	if _, err := os.Stat(jobsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("jobs directory does not exist: %s", jobsDir)
	}

	// Find all .yaml and .yml files
	matches, err := filepath.Glob(filepath.Join(jobsDir, "*.yaml"))
	if err != nil {
		return nil, fmt.Errorf("globbing yaml files: %w", err)
	}
	ymlMatches, err := filepath.Glob(filepath.Join(jobsDir, "*.yml"))
	if err != nil {
		return nil, fmt.Errorf("globbing yml files: %w", err)
	}
	matches = append(matches, ymlMatches...)

	if len(matches) == 0 {
		return nil, fmt.Errorf("no .yaml or .yml files found in %s", jobsDir)
	}

	jobs := make(map[string]*Job)

	for _, path := range matches {
		fileJobs, err := loadJobFile(path, defaults)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", path, err)
		}

		// Merge jobs from this file
		for name, job := range fileJobs {
			if _, exists := jobs[name]; exists {
				return nil, fmt.Errorf("duplicate job name %q (found in %s)", name, path)
			}
			jobs[name] = job
		}
	}

	return jobs, nil
}

// loadJobFile loads jobs from a single YAML file.
// Jobs are defined as top-level keys in the YAML.
func loadJobFile(path string, defaults GlobalDefaults) (map[string]*Job, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	// Parse as map of job name -> job config
	var rawJobs map[string]*Job
	if err := yaml.Unmarshal(data, &rawJobs); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}

	// Apply defaults and set job names
	jobs := make(map[string]*Job)
	for name, job := range rawJobs {
		if job == nil {
			return nil, fmt.Errorf("job %q is empty or null", name)
		}

		// Set the job name from the map key
		job.Name = name

		// Apply global defaults if fields are not set
		applyDefaults(job, defaults)

		// Expand paths
		if err := expandJobPaths(job); err != nil {
			return nil, fmt.Errorf("job %q: %w", name, err)
		}

		jobs[name] = job
	}

	return jobs, nil
}

// applyDefaults applies global defaults to a job where not already set.
func applyDefaults(job *Job, defaults GlobalDefaults) {
	// Apply retention defaults
	if job.Retention.KeepHourly == 0 && defaults.Retention.KeepHourly > 0 {
		job.Retention.KeepHourly = defaults.Retention.KeepHourly
	}
	if job.Retention.KeepDaily == 0 && defaults.Retention.KeepDaily > 0 {
		job.Retention.KeepDaily = defaults.Retention.KeepDaily
	}
	if job.Retention.KeepWeekly == 0 && defaults.Retention.KeepWeekly > 0 {
		job.Retention.KeepWeekly = defaults.Retention.KeepWeekly
	}

	// Apply rsync defaults (only if not explicitly set)
	// Note: For booleans, we can't distinguish between false and unset,
	// so we only apply defaults for true values from global config
	// This is a limitation of the simple merge strategy
}

// expandJobPaths expands ~ and validates paths in a job.
func expandJobPaths(job *Job) error {
	// Expand source paths
	for i, src := range job.Sources {
		expanded := expandPath(src)
		if !filepath.IsAbs(expanded) {
			return fmt.Errorf("source path must be absolute: %s", src)
		}
		job.Sources[i] = expanded
	}

	// Expand destination path
	job.Destination.Path = expandPath(job.Destination.Path)
	if !filepath.IsAbs(job.Destination.Path) {
		return fmt.Errorf("destination path must be absolute: %s", job.Destination.Path)
	}

	// Expand identity file if present
	if job.Destination.IdentityFile != "" {
		job.Destination.IdentityFile = expandPath(job.Destination.IdentityFile)
	}

	return nil
}

// expandPath expands ~ to home directory.
func expandPath(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return path // Return as-is if we can't get home dir
	}

	if path == "~" {
		return home
	}

	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}

	return path
}

// Validate checks that the configuration is valid and complete.
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("config is nil")
	}

	if len(c.Jobs) == 0 {
		return fmt.Errorf("no jobs configured")
	}

	for name, job := range c.Jobs {
		if err := validateJob(job); err != nil {
			return fmt.Errorf("job %q: %w", name, err)
		}
	}

	return nil
}

// validateJob validates a single job configuration.
func validateJob(job *Job) error {
	if job == nil {
		return fmt.Errorf("job is nil")
	}

	// Validate sources
	if len(job.Sources) == 0 {
		return fmt.Errorf("no sources specified")
	}

	for i, src := range job.Sources {
		if src == "" {
			return fmt.Errorf("source[%d] is empty", i)
		}
		if !filepath.IsAbs(src) {
			return fmt.Errorf("source path must be absolute: %s", src)
		}
	}

	// Validate destination
	if err := validateDestination(&job.Destination); err != nil {
		return fmt.Errorf("destination: %w", err)
	}

	// Validate retention
	if err := validateRetention(&job.Retention); err != nil {
		return fmt.Errorf("retention: %w", err)
	}

	return nil
}

// validateDestination validates destination configuration.
func validateDestination(dest *Destination) error {
	if dest.Type == "" {
		return fmt.Errorf("type is required")
	}

	if dest.Type != "local" && dest.Type != "ssh" {
		return fmt.Errorf("type must be 'local' or 'ssh', got %q", dest.Type)
	}

	if dest.Path == "" {
		return fmt.Errorf("path is required")
	}

	if !filepath.IsAbs(dest.Path) {
		return fmt.Errorf("path must be absolute: %s", dest.Path)
	}

	// SSH-specific validation
	if dest.Type == "ssh" {
		if dest.User == "" {
			return fmt.Errorf("user is required for ssh destination")
		}
		if dest.Host == "" {
			return fmt.Errorf("host is required for ssh destination")
		}
		if dest.Port < 0 || dest.Port > 65535 {
			return fmt.Errorf("invalid port: %d", dest.Port)
		}
	}

	return nil
}

// validateRetention validates retention configuration.
func validateRetention(ret *Retention) error {
	if ret.KeepHourly < 0 {
		return fmt.Errorf("keep_hourly must be non-negative, got %d", ret.KeepHourly)
	}
	if ret.KeepDaily < 0 {
		return fmt.Errorf("keep_daily must be non-negative, got %d", ret.KeepDaily)
	}
	if ret.KeepWeekly < 0 {
		return fmt.Errorf("keep_weekly must be non-negative, got %d", ret.KeepWeekly)
	}

	// At least one retention policy should be set
	if ret.KeepHourly == 0 && ret.KeepDaily == 0 && ret.KeepWeekly == 0 {
		return fmt.Errorf("at least one retention policy must be set (keep_hourly, keep_daily, or keep_weekly)")
	}

	return nil
}
