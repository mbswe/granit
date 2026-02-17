// Package destination provides abstractions for local and SSH backup destinations.
package destination

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LocalDestination implements Destination for local filesystem paths.
type LocalDestination struct {
	basePath string
}

// NewLocal creates a new local destination.
func NewLocal(path string) *LocalDestination {
	return &LocalDestination{basePath: path}
}

// EnsureSnapshotDir ensures the snapshots directory exists.
func (d *LocalDestination) EnsureSnapshotDir() error {
	snapshotsDir := filepath.Join(d.basePath, "snapshots")
	if err := os.MkdirAll(snapshotsDir, 0755); err != nil {
		return fmt.Errorf("failed to create snapshots directory: %w", err)
	}
	return nil
}

// GetCurrentTarget returns the path that "current" symlink points to.
func (d *LocalDestination) GetCurrentTarget() (string, error) {
	currentLink := filepath.Join(d.basePath, "current")

	// Check if symlink exists
	info, err := os.Lstat(currentLink)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil // No current symlink yet (first run)
		}
		return "", fmt.Errorf("failed to stat current symlink: %w", err)
	}

	// Verify it's a symlink
	if info.Mode()&os.ModeSymlink == 0 {
		return "", fmt.Errorf("current exists but is not a symlink")
	}

	// Read the symlink target
	target, err := os.Readlink(currentLink)
	if err != nil {
		return "", fmt.Errorf("failed to read current symlink: %w", err)
	}

	// Return just the snapshot name (strip "snapshots/" prefix if present)
	if strings.HasPrefix(target, "snapshots/") {
		return target[len("snapshots/"):], nil
	}

	return target, nil
}

// GetSnapshotsPath returns the base path for snapshots.
func (d *LocalDestination) GetSnapshotsPath() string {
	return filepath.Join(d.basePath, "snapshots")
}

// GetRsyncTarget returns the local path for rsync.
func (d *LocalDestination) GetRsyncTarget() string {
	return d.basePath
}

// UpdateCurrentSymlink atomically updates the "current" symlink.
func (d *LocalDestination) UpdateCurrentSymlink(snapshotName string) error {
	currentLink := filepath.Join(d.basePath, "current")
	tempLink := filepath.Join(d.basePath, "current.new")

	// Create relative symlink to snapshots/snapshotName
	target := filepath.Join("snapshots", snapshotName)

	// Create the new symlink with a temporary name
	if err := os.Symlink(target, tempLink); err != nil {
		return fmt.Errorf("failed to create temporary symlink: %w", err)
	}

	// Atomically rename the temporary symlink to "current"
	// This works even if "current" already exists
	if err := os.Rename(tempLink, currentLink); err != nil {
		// Clean up temporary symlink on failure
		os.Remove(tempLink)
		return fmt.Errorf("failed to update current symlink: %w", err)
	}

	return nil
}

// ListSnapshots returns all snapshot directory names.
func (d *LocalDestination) ListSnapshots() ([]string, error) {
	snapshotsDir := d.GetSnapshotsPath()

	// Read directory entries
	entries, err := os.ReadDir(snapshotsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil // No snapshots yet
		}
		return nil, fmt.Errorf("failed to read snapshots directory: %w", err)
	}

	// Collect snapshot names (directories only, skip .incomplete)
	var snapshots []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Skip .incomplete directories
		if strings.HasSuffix(name, ".incomplete") {
			continue
		}

		snapshots = append(snapshots, name)
	}

	return snapshots, nil
}

// RemoveSnapshot deletes a snapshot directory.
func (d *LocalDestination) RemoveSnapshot(snapshotName string) error {
	snapshotPath := filepath.Join(d.GetSnapshotsPath(), snapshotName)

	// Verify it exists and is a directory
	info, err := os.Stat(snapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Already gone, that's fine
		}
		return fmt.Errorf("failed to stat snapshot: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("snapshot path exists but is not a directory: %s", snapshotPath)
	}

	// Remove the entire directory tree
	if err := os.RemoveAll(snapshotPath); err != nil {
		return fmt.Errorf("failed to remove snapshot: %w", err)
	}

	return nil
}
