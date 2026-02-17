// Package destination provides abstractions for local and SSH backup destinations.
package destination

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/magnus/granit/internal/config"
)

// SSHDestination implements Destination for remote SSH paths.
type SSHDestination struct {
	config config.Destination
}

// NewSSH creates a new SSH destination.
func NewSSH(cfg config.Destination) *SSHDestination {
	return &SSHDestination{config: cfg}
}

// buildSSHCommand builds an SSH command with the configured options.
func (d *SSHDestination) buildSSHCommand(remoteCommand string) *exec.Cmd {
	args := []string{}

	// Add port if specified
	if d.config.Port > 0 {
		args = append(args, "-p", strconv.Itoa(d.config.Port))
	}

	// Add identity file if specified
	if d.config.IdentityFile != "" {
		args = append(args, "-i", d.config.IdentityFile)
	}

	// Add any extra SSH arguments
	args = append(args, d.config.SSHArgs...)

	// Add user@host
	target := fmt.Sprintf("%s@%s", d.config.User, d.config.Host)
	args = append(args, target)

	// Add the remote command
	args = append(args, remoteCommand)

	return exec.Command("ssh", args...)
}

// EnsureSnapshotDir ensures the snapshots directory exists on the remote host.
func (d *SSHDestination) EnsureSnapshotDir() error {
	snapshotsPath := filepath.Join(d.config.Path, "snapshots")
	remoteCommand := fmt.Sprintf("mkdir -p %s", snapshotsPath)

	cmd := d.buildSSHCommand(remoteCommand)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create remote snapshots directory: %w (output: %s)", err, string(output))
	}

	return nil
}

// GetCurrentTarget returns the path that "current" symlink points to on remote.
func (d *SSHDestination) GetCurrentTarget() (string, error) {
	currentLink := filepath.Join(d.config.Path, "current")

	// Use readlink to get the symlink target
	// -f would resolve to absolute path, we just want the link target
	remoteCommand := fmt.Sprintf("readlink %s 2>/dev/null || true", currentLink)

	cmd := d.buildSSHCommand(remoteCommand)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to read remote current symlink: %w", err)
	}

	target := strings.TrimSpace(string(output))

	// If empty, no symlink exists yet
	if target == "" {
		return "", nil
	}

	// Return just the snapshot name (strip "snapshots/" prefix if present)
	if strings.HasPrefix(target, "snapshots/") {
		return target[len("snapshots/"):], nil
	}

	return target, nil
}

// GetSnapshotsPath returns the base path for snapshots.
func (d *SSHDestination) GetSnapshotsPath() string {
	return filepath.Join(d.config.Path, "snapshots")
}

// GetRsyncTarget returns the rsync SSH target string (user@host:path).
func (d *SSHDestination) GetRsyncTarget() string {
	return fmt.Sprintf("%s@%s:%s", d.config.User, d.config.Host, d.config.Path)
}

// UpdateCurrentSymlink atomically updates the "current" symlink on remote.
func (d *SSHDestination) UpdateCurrentSymlink(snapshotName string) error {
	// Use the atomic symlink update pattern:
	// 1. Create new symlink with temp name
	// 2. Rename temp to final (atomic on most filesystems)

	currentLink := filepath.Join(d.config.Path, "current")
	tempLink := filepath.Join(d.config.Path, "current.new")
	target := filepath.Join("snapshots", snapshotName)

	// Build command: create temp symlink, then atomically rename
	// Use ; to run both commands, the second only runs if first succeeds
	remoteCommand := fmt.Sprintf("ln -sfn %s %s && mv -f %s %s",
		target, tempLink, tempLink, currentLink)

	cmd := d.buildSSHCommand(remoteCommand)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to update remote current symlink: %w (output: %s)", err, string(output))
	}

	return nil
}

// ListSnapshots returns all snapshot directory names from remote.
func (d *SSHDestination) ListSnapshots() ([]string, error) {
	snapshotsDir := d.GetSnapshotsPath()

	// List directories, exclude .incomplete
	// Use -1 for one per line, -A to show hidden but not . and ..
	remoteCommand := fmt.Sprintf("ls -1 %s 2>/dev/null || true", snapshotsDir)

	cmd := d.buildSSHCommand(remoteCommand)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list remote snapshots: %w", err)
	}

	// Parse output
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	var snapshots []string
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip .incomplete directories
		if strings.HasSuffix(line, ".incomplete") {
			continue
		}

		snapshots = append(snapshots, line)
	}

	return snapshots, nil
}

// RemoveSnapshot deletes a snapshot directory on remote.
func (d *SSHDestination) RemoveSnapshot(snapshotName string) error {
	snapshotPath := filepath.Join(d.GetSnapshotsPath(), snapshotName)

	// Use rm -rf to remove the directory
	remoteCommand := fmt.Sprintf("rm -rf %s", snapshotPath)

	cmd := d.buildSSHCommand(remoteCommand)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to remove remote snapshot: %w (output: %s)", err, string(output))
	}

	return nil
}
