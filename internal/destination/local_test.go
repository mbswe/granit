package destination

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewLocal(t *testing.T) {
	path := "/tmp/test-backup"
	dest := NewLocal(path)

	if dest == nil {
		t.Fatal("NewLocal() returned nil")
	}

	if dest.basePath != path {
		t.Errorf("basePath = %q, want %q", dest.basePath, path)
	}
}

func TestLocalDestination_GetSnapshotsPath(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	path := dest.GetSnapshotsPath()
	expected := filepath.Join(tmpDir, "snapshots")

	if path != expected {
		t.Errorf("GetSnapshotsPath() = %q, want %q", path, expected)
	}
}

func TestLocalDestination_EnsureSnapshotDir(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	err := dest.EnsureSnapshotDir()
	if err != nil {
		t.Fatalf("EnsureSnapshotDir() error = %v", err)
	}

	// Verify directory was created
	snapshotsPath := filepath.Join(tmpDir, "snapshots")
	info, err := os.Stat(snapshotsPath)
	if err != nil {
		t.Fatalf("snapshots directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Error("snapshots path exists but is not a directory")
	}
}

func TestLocalDestination_GetCurrentTarget(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	// No symlink yet - should return empty string
	target, err := dest.GetCurrentTarget()
	if err != nil {
		t.Fatalf("GetCurrentTarget() error = %v", err)
	}
	if target != "" {
		t.Errorf("GetCurrentTarget() = %q, want empty string", target)
	}

	// Create a symlink
	snapshotsDir := filepath.Join(tmpDir, "snapshots")
	os.MkdirAll(snapshotsDir, 0755)
	snapshotName := "2026-02-17_120000"
	os.MkdirAll(filepath.Join(snapshotsDir, snapshotName), 0755)

	currentLink := filepath.Join(tmpDir, "current")
	os.Symlink(filepath.Join("snapshots", snapshotName), currentLink)

	// Now should return the snapshot name
	target, err = dest.GetCurrentTarget()
	if err != nil {
		t.Fatalf("GetCurrentTarget() error = %v", err)
	}
	if target != snapshotName {
		t.Errorf("GetCurrentTarget() = %q, want %q", target, snapshotName)
	}
}

func TestLocalDestination_GetRsyncTarget(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	target := dest.GetRsyncTarget()
	if target != tmpDir {
		t.Errorf("GetRsyncTarget() = %q, want %q", target, tmpDir)
	}
}

func TestLocalDestination_ListSnapshots(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	// Empty directory - should return empty list
	snapshots, err := dest.ListSnapshots()
	if err != nil {
		t.Fatalf("ListSnapshots() error = %v", err)
	}
	if len(snapshots) != 0 {
		t.Errorf("ListSnapshots() returned %d snapshots, want 0", len(snapshots))
	}

	// Create some snapshots
	snapshotsDir := filepath.Join(tmpDir, "snapshots")
	os.MkdirAll(snapshotsDir, 0755)

	expected := []string{"2026-02-17_100000", "2026-02-17_110000", "2026-02-17_120000"}
	for _, name := range expected {
		os.MkdirAll(filepath.Join(snapshotsDir, name), 0755)
	}

	// Create an .incomplete directory (should be filtered out)
	os.MkdirAll(filepath.Join(snapshotsDir, "2026-02-17_130000.incomplete"), 0755)

	// Create a file (should be filtered out)
	os.WriteFile(filepath.Join(snapshotsDir, "somefile.txt"), []byte("test"), 0644)

	// List snapshots
	snapshots, err = dest.ListSnapshots()
	if err != nil {
		t.Fatalf("ListSnapshots() error = %v", err)
	}

	if len(snapshots) != len(expected) {
		t.Errorf("ListSnapshots() returned %d snapshots, want %d", len(snapshots), len(expected))
	}

	// Verify all expected snapshots are present
	snapshotMap := make(map[string]bool)
	for _, s := range snapshots {
		snapshotMap[s] = true
	}

	for _, exp := range expected {
		if !snapshotMap[exp] {
			t.Errorf("ListSnapshots() missing expected snapshot: %s", exp)
		}
	}
}

func TestLocalDestination_RemoveSnapshot(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	// Create snapshots directory and a snapshot
	snapshotsDir := filepath.Join(tmpDir, "snapshots")
	os.MkdirAll(snapshotsDir, 0755)

	snapshotName := "2026-02-17_120000"
	snapshotPath := filepath.Join(snapshotsDir, snapshotName)
	os.MkdirAll(snapshotPath, 0755)

	// Create some files in the snapshot
	os.WriteFile(filepath.Join(snapshotPath, "file1.txt"), []byte("test"), 0644)
	os.MkdirAll(filepath.Join(snapshotPath, "subdir"), 0755)
	os.WriteFile(filepath.Join(snapshotPath, "subdir", "file2.txt"), []byte("test"), 0644)

	// Remove the snapshot
	err := dest.RemoveSnapshot(snapshotName)
	if err != nil {
		t.Fatalf("RemoveSnapshot() error = %v", err)
	}

	// Verify it's gone
	if _, err := os.Stat(snapshotPath); !os.IsNotExist(err) {
		t.Error("Snapshot directory still exists after removal")
	}

	// Removing non-existent snapshot should not error
	err = dest.RemoveSnapshot("nonexistent")
	if err != nil {
		t.Errorf("RemoveSnapshot(nonexistent) error = %v, want nil", err)
	}
}

func TestLocalDestination_UpdateCurrentSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	dest := NewLocal(tmpDir)

	// Create snapshots directory and a snapshot
	snapshotsDir := filepath.Join(tmpDir, "snapshots")
	os.MkdirAll(snapshotsDir, 0755)

	snapshotName := "2026-02-17_120000"
	os.MkdirAll(filepath.Join(snapshotsDir, snapshotName), 0755)

	// Update the symlink
	err := dest.UpdateCurrentSymlink(snapshotName)
	if err != nil {
		t.Fatalf("UpdateCurrentSymlink() error = %v", err)
	}

	// Verify symlink was created
	currentLink := filepath.Join(tmpDir, "current")
	info, err := os.Lstat(currentLink)
	if err != nil {
		t.Fatalf("current symlink was not created: %v", err)
	}

	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("current exists but is not a symlink")
	}

	// Verify symlink target
	target, err := os.Readlink(currentLink)
	if err != nil {
		t.Fatalf("failed to read symlink: %v", err)
	}

	expectedTarget := filepath.Join("snapshots", snapshotName)
	if target != expectedTarget {
		t.Errorf("symlink target = %q, want %q", target, expectedTarget)
	}

	// Update to a new snapshot (test atomic update)
	newSnapshotName := "2026-02-17_130000"
	os.MkdirAll(filepath.Join(snapshotsDir, newSnapshotName), 0755)

	err = dest.UpdateCurrentSymlink(newSnapshotName)
	if err != nil {
		t.Fatalf("UpdateCurrentSymlink() second call error = %v", err)
	}

	// Verify updated target
	target, err = os.Readlink(currentLink)
	if err != nil {
		t.Fatalf("failed to read updated symlink: %v", err)
	}

	expectedTarget = filepath.Join("snapshots", newSnapshotName)
	if target != expectedTarget {
		t.Errorf("updated symlink target = %q, want %q", target, expectedTarget)
	}
}

// Test that LocalDestination implements the Destination interface
func TestLocalDestination_ImplementsInterface(t *testing.T) {
	var _ Destination = (*LocalDestination)(nil)
}

// Integration test: create a real directory structure
func TestLocalDestination_RealDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a snapshots directory structure
	snapshotsDir := filepath.Join(tmpDir, "snapshots")
	if err := os.MkdirAll(snapshotsDir, 0755); err != nil {
		t.Fatalf("Failed to create snapshots dir: %v", err)
	}

	// Create some snapshot directories
	snapshots := []string{"2026-02-17_100000", "2026-02-17_110000", "2026-02-17_120000"}
	for _, snap := range snapshots {
		snapPath := filepath.Join(snapshotsDir, snap)
		if err := os.MkdirAll(snapPath, 0755); err != nil {
			t.Fatalf("Failed to create snapshot dir: %v", err)
		}
	}

	// Create a current symlink
	currentLink := filepath.Join(tmpDir, "current")
	latestSnapshot := filepath.Join("snapshots", snapshots[len(snapshots)-1])
	if err := os.Symlink(latestSnapshot, currentLink); err != nil {
		t.Fatalf("Failed to create current symlink: %v", err)
	}

	// Verify structure was created
	info, err := os.Lstat(currentLink)
	if err != nil {
		t.Fatalf("Failed to stat current symlink: %v", err)
	}

	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("current is not a symlink")
	}

	target, err := os.Readlink(currentLink)
	if err != nil {
		t.Fatalf("Failed to read symlink: %v", err)
	}

	if target != latestSnapshot {
		t.Errorf("symlink target = %q, want %q", target, latestSnapshot)
	}

	// This validates the structure we'll need to work with in Phase 2
	t.Logf("Successfully created test directory structure with %d snapshots", len(snapshots))
}
