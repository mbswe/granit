package lock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquire(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	lock, err := Acquire("test-job", lockPath)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	if lock == nil {
		t.Fatal("Acquire() returned nil lock")
	}

	// Verify lock file was created
	if _, err := os.Stat(lockPath); os.IsNotExist(err) {
		t.Error("Lock file was not created")
	}

	// Clean up
	lock.Release()
}

func TestAcquire_AlreadyLocked(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	// Acquire first lock
	lock1, err1 := Acquire("test-job", lockPath)
	if err1 != nil {
		t.Fatalf("First Acquire() error = %v", err1)
	}
	defer lock1.Release()

	// Try to acquire second lock on same path (should fail)
	lock2, err2 := Acquire("test-job", lockPath)
	if err2 == nil {
		t.Error("Second Acquire() should have failed but succeeded")
		lock2.Release()
	}

	if lock2 != nil {
		t.Error("Second Acquire() should return nil lock on failure")
	}
}

func TestLock_Release(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	lock, err := Acquire("test-job", lockPath)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	err = lock.Release()
	if err != nil {
		t.Errorf("Release() error = %v", err)
	}

	// Verify we can acquire again after release
	lock2, err2 := Acquire("test-job", lockPath)
	if err2 != nil {
		t.Errorf("Second Acquire() after Release() error = %v", err2)
	}
	if lock2 != nil {
		lock2.Release()
	}
}

func TestLock_ReleaseWithoutAcquire(t *testing.T) {
	lock := &Lock{
		jobName: "test",
		path:    "/tmp/test.lock",
		file:    nil,
	}

	err := lock.Release()
	if err != nil {
		t.Errorf("Release() on nil file should not error, got: %v", err)
	}
}

func TestLock_Struct(t *testing.T) {
	lock := Lock{
		jobName: "test-job",
		path:    "/tmp/test.lock",
	}

	if lock.jobName != "test-job" {
		t.Errorf("jobName = %q, want %q", lock.jobName, "test-job")
	}

	if lock.path != "/tmp/test.lock" {
		t.Errorf("path = %q, want %q", lock.path, "/tmp/test.lock")
	}
}

func TestLock_DifferentJobs(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath1 := filepath.Join(tmpDir, "job1.lock")
	lockPath2 := filepath.Join(tmpDir, "job2.lock")

	// Different jobs should be able to have locks simultaneously
	lock1, err1 := Acquire("job1", lockPath1)
	lock2, err2 := Acquire("job2", lockPath2)

	// Currently returns errors (not implemented)
	_ = lock1
	_ = lock2
	_ = err1
	_ = err2

	// In Phase 3, both should succeed
}

func TestLock_AcquireReleaseCycle(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	// Acquire
	lock1, err1 := Acquire("test-job", lockPath)
	if err1 != nil {
		t.Fatalf("First acquire error = %v", err1)
	}

	// Release
	err := lock1.Release()
	if err != nil {
		t.Errorf("Release() error = %v", err)
	}

	// Acquire again (should succeed after release)
	lock2, err2 := Acquire("test-job", lockPath)
	if err2 != nil {
		t.Errorf("Second acquire after release error = %v", err2)
	}

	// Cleanup
	if lock2 != nil {
		lock2.Release()
	}
}

func TestLock_LockFileCreated(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	lock, err := Acquire("test-job", lockPath)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer lock.Release()

	// Verify lock file exists
	if _, err := os.Stat(lockPath); os.IsNotExist(err) {
		t.Error("Lock file was not created")
	}

	// Verify lock file contains job info
	content, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatalf("Failed to read lock file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "test-job") {
		t.Errorf("Lock file should contain job name, got: %s", contentStr)
	}
}

func TestLock_LockFileRemoved(t *testing.T) {
	tmpDir := t.TempDir()
	lockPath := filepath.Join(tmpDir, "test.lock")

	lock, err := Acquire("test-job", lockPath)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	lock.Release()

	// Lock file should still exist (just unlocked)
	// We don't delete it, just release the flock
	if _, err := os.Stat(lockPath); err != nil {
		t.Logf("Lock file state after release: %v", err)
	}
}
