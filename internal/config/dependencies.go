// Package config handles loading and parsing YAML configuration files.
package config

import (
	"fmt"
	"os/exec"
)

// CheckDependencies validates that required external commands are available.
func CheckDependencies() error {
	// Check for rsync
	if _, err := exec.LookPath("rsync"); err != nil {
		return fmt.Errorf("rsync not found in PATH: please install rsync")
	}

	return nil
}

// GetRsyncVersion returns the rsync version string, or an error if rsync is not available.
func GetRsyncVersion() (string, error) {
	cmd := exec.Command("rsync", "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get rsync version: %w", err)
	}

	return string(output), nil
}
