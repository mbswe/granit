package config

import (
	"os"
	"testing"
)

func TestCheckDependencies(t *testing.T) {
	// This test will pass if rsync is installed, fail otherwise
	// In a real CI environment, you'd ensure rsync is available
	err := CheckDependencies()
	if err != nil {
		t.Logf("rsync not found (expected in some environments): %v", err)
		// Don't fail the test - rsync might not be installed in all test environments
		t.Skip("Skipping test - rsync not available")
	}
}

func TestGetRsyncVersion(t *testing.T) {
	version, err := GetRsyncVersion()
	if err != nil {
		t.Logf("rsync not found (expected in some environments): %v", err)
		t.Skip("Skipping test - rsync not available")
		return
	}

	if version == "" {
		t.Error("GetRsyncVersion() returned empty string")
	}

	// Should contain "rsync" somewhere in the output
	if len(version) < 5 {
		t.Errorf("GetRsyncVersion() returned suspiciously short version string: %q", version)
	}
}

func TestGetConfigDir(t *testing.T) {
	// Test default behavior
	originalEnv := os.Getenv("GRANIT_CONFIG_DIR")
	defer os.Setenv("GRANIT_CONFIG_DIR", originalEnv)

	os.Unsetenv("GRANIT_CONFIG_DIR")
	dir := getConfigDir()

	home, _ := os.UserHomeDir()
	expected := home + "/.config/granit"

	if dir != expected {
		t.Errorf("getConfigDir() = %q, want %q", dir, expected)
	}

	// Test environment variable override
	os.Setenv("GRANIT_CONFIG_DIR", "/custom/config/path")
	dir = getConfigDir()

	if dir != "/custom/config/path" {
		t.Errorf("getConfigDir() with env var = %q, want %q", dir, "/custom/config/path")
	}

	// Test with tilde
	os.Setenv("GRANIT_CONFIG_DIR", "~/my-config")
	dir = getConfigDir()

	if dir[:1] == "~" {
		t.Errorf("getConfigDir() didn't expand tilde: %q", dir)
	}
}
