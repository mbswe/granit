// Package config handles loading and parsing YAML configuration files.
package config

// Config represents the complete configuration for granit.
type Config struct {
	Jobs map[string]*Job
}

// Job represents a single backup job configuration.
type Job struct {
	Name        string       `yaml:"-"` // Set from map key, not from YAML
	Sources     []string     `yaml:"sources"`
	Destination Destination  `yaml:"destination"`
	Excludes    []string     `yaml:"excludes,omitempty"`
	Retention   Retention    `yaml:"retention,omitempty"`
	RsyncOpts   RsyncOptions `yaml:"rsync,omitempty"`
}

// Destination describes where backups are stored.
type Destination struct {
	Type string `yaml:"type"` // "local" or "ssh"
	Path string `yaml:"path"` // absolute path

	// SSH-specific fields
	User         string   `yaml:"user,omitempty"`
	Host         string   `yaml:"host,omitempty"`
	Port         int      `yaml:"port,omitempty"`
	IdentityFile string   `yaml:"identity_file,omitempty"`
	SSHArgs      []string `yaml:"ssh_args,omitempty"` // extra SSH arguments
}

// Retention defines how many snapshots to keep.
type Retention struct {
	KeepHourly int `yaml:"keep_hourly,omitempty"` // keep last N hourly snapshots
	KeepDaily  int `yaml:"keep_daily,omitempty"`  // keep latest per day for N days
	KeepWeekly int `yaml:"keep_weekly,omitempty"` // keep latest per ISO week for N weeks
}

// RsyncOptions contains rsync behavior flags.
type RsyncOptions struct {
	Delete        bool     `yaml:"delete,omitempty"`
	Compress      bool     `yaml:"compress,omitempty"`
	HardLinks     bool     `yaml:"hard_links,omitempty"` // -H
	ACLs          bool     `yaml:"acls,omitempty"`       // -A
	Xattrs        bool     `yaml:"xattrs,omitempty"`     // -X
	NumericIDs    bool     `yaml:"numeric_ids,omitempty"`
	OneFileSystem bool     `yaml:"one_file_system,omitempty"`
	ExtraArgs     []string `yaml:"extra_args,omitempty"`
}
