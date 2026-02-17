package destination

import (
	"testing"

	"github.com/magnus/granit/internal/config"
)

func TestNewSSH(t *testing.T) {
	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}

	dest := NewSSH(cfg)

	if dest == nil {
		t.Fatal("NewSSH() returned nil")
	}

	if dest.config.User != "backup" {
		t.Errorf("User = %q, want %q", dest.config.User, "backup")
	}

	if dest.config.Host != "nas.local" {
		t.Errorf("Host = %q, want %q", dest.config.Host, "nas.local")
	}
}

func TestSSHDestination_GetSnapshotsPath(t *testing.T) {
	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently returns empty string (not implemented)
	path := dest.GetSnapshotsPath()
	_ = path // Will be tested in Phase 2
}

func TestSSHDestination_EnsureSnapshotDir(t *testing.T) {
	t.Skip("Skipping SSH test - requires real SSH connection")

	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently not implemented
	err := dest.EnsureSnapshotDir()
	if err != nil {
		t.Logf("EnsureSnapshotDir() error (expected, not yet implemented): %v", err)
	}
}

func TestSSHDestination_GetCurrentTarget(t *testing.T) {
	t.Skip("Skipping SSH test - requires real SSH connection")

	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently not implemented
	target, err := dest.GetCurrentTarget()
	if err != nil {
		t.Logf("GetCurrentTarget() error (expected, not yet implemented): %v", err)
	}
	_ = target
}

func TestSSHDestination_GetRsyncTarget(t *testing.T) {
	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently returns empty string
	target := dest.GetRsyncTarget()
	_ = target // Will be tested in Phase 2
}

func TestSSHDestination_ListSnapshots(t *testing.T) {
	t.Skip("Skipping SSH test - requires real SSH connection")

	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently not implemented
	snapshots, err := dest.ListSnapshots()
	if err != nil {
		t.Logf("ListSnapshots() error (expected, not yet implemented): %v", err)
	}
	_ = snapshots
}

func TestSSHDestination_RemoveSnapshot(t *testing.T) {
	t.Skip("Skipping SSH test - requires real SSH connection")

	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently not implemented
	err := dest.RemoveSnapshot("test-snapshot")
	if err != nil {
		t.Logf("RemoveSnapshot() error (expected, not yet implemented): %v", err)
	}
}

func TestSSHDestination_UpdateCurrentSymlink(t *testing.T) {
	t.Skip("Skipping SSH test - requires real SSH connection")

	cfg := config.Destination{
		Type: "ssh",
		User: "backup",
		Host: "nas.local",
		Path: "/volume1/backups",
	}
	dest := NewSSH(cfg)

	// Currently not implemented
	err := dest.UpdateCurrentSymlink("2026-02-17_120000")
	if err != nil {
		t.Logf("UpdateCurrentSymlink() error (expected, not yet implemented): %v", err)
	}
}

// Test that SSHDestination implements the Destination interface
func TestSSHDestination_ImplementsInterface(t *testing.T) {
	var _ Destination = (*SSHDestination)(nil)
}

func TestSSHDestination_ConfigTypes(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Destination
	}{
		{
			name: "minimal config",
			cfg: config.Destination{
				Type: "ssh",
				User: "user",
				Host: "host",
				Path: "/path",
			},
		},
		{
			name: "with port",
			cfg: config.Destination{
				Type: "ssh",
				User: "user",
				Host: "host",
				Path: "/path",
				Port: 2222,
			},
		},
		{
			name: "with identity file",
			cfg: config.Destination{
				Type:         "ssh",
				User:         "user",
				Host:         "host",
				Path:         "/path",
				IdentityFile: "/home/user/.ssh/id_rsa",
			},
		},
		{
			name: "with ssh args",
			cfg: config.Destination{
				Type:    "ssh",
				User:    "user",
				Host:    "host",
				Path:    "/path",
				SSHArgs: []string{"-o", "StrictHostKeyChecking=no"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest := NewSSH(tt.cfg)
			if dest == nil {
				t.Fatal("NewSSH() returned nil")
			}

			if dest.config.User != tt.cfg.User {
				t.Errorf("User = %q, want %q", dest.config.User, tt.cfg.User)
			}

			if dest.config.Host != tt.cfg.Host {
				t.Errorf("Host = %q, want %q", dest.config.Host, tt.cfg.Host)
			}

			if dest.config.Path != tt.cfg.Path {
				t.Errorf("Path = %q, want %q", dest.config.Path, tt.cfg.Path)
			}

			if dest.config.Port != tt.cfg.Port {
				t.Errorf("Port = %d, want %d", dest.config.Port, tt.cfg.Port)
			}
		})
	}
}
