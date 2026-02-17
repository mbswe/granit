// Package destination provides abstractions for local and SSH backup destinations.
package destination

import (
	"fmt"

	"github.com/magnus/granit/internal/config"
)

// Destination represents a backup target (local or remote).
type Destination interface {
	// EnsureSnapshotDir ensures the snapshots directory exists at the destination.
	EnsureSnapshotDir() error

	// GetCurrentTarget returns the path that the "current" symlink points to, or empty if not set.
	GetCurrentTarget() (string, error)

	// GetSnapshotsPath returns the base path for snapshots.
	GetSnapshotsPath() string

	// GetRsyncTarget returns the rsync target string (local path or user@host:path).
	GetRsyncTarget() string

	// UpdateCurrentSymlink atomically updates the "current" symlink to point to the new snapshot.
	UpdateCurrentSymlink(snapshotName string) error

	// ListSnapshots returns all snapshot directory names.
	ListSnapshots() ([]string, error)

	// RemoveSnapshot deletes a snapshot directory.
	RemoveSnapshot(snapshotName string) error
}

// New creates a destination based on the config.
func New(cfg config.Destination) (Destination, error) {
	switch cfg.Type {
	case "local":
		return NewLocal(cfg.Path), nil
	case "ssh":
		return NewSSH(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported destination type: %s", cfg.Type)
	}
}
