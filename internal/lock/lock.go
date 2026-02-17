// Package lock provides file-based locking to prevent concurrent job execution.
package lock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Lock represents a file lock for a specific job.
type Lock struct {
	jobName string
	path    string
	file    *os.File
}

// Acquire attempts to acquire a lock for the given job.
// Returns an error if the lock is already held.
func Acquire(jobName string, lockPath string) (*Lock, error) {
	// Ensure lock directory exists
	lockDir := filepath.Dir(lockPath)
	if err := os.MkdirAll(lockDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create lock directory: %w", err)
	}

	// Open or create lock file
	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open lock file: %w", err)
	}

	// Try to acquire exclusive lock (non-blocking)
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		file.Close()
		if err == syscall.EWOULDBLOCK {
			return nil, fmt.Errorf("job %q is already running (lock held)", jobName)
		}
		return nil, fmt.Errorf("failed to acquire lock: %w", err)
	}

	// Write job name and PID to lock file for debugging
	pid := os.Getpid()
	lockInfo := fmt.Sprintf("%s (PID: %d)\n", jobName, pid)
	file.Truncate(0)
	file.Seek(0, 0)
	file.WriteString(lockInfo)
	file.Sync()

	return &Lock{
		jobName: jobName,
		path:    lockPath,
		file:    file,
	}, nil
}

// Release releases the lock.
func (l *Lock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}

	// Unlock the file
	err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	if err != nil {
		// Still try to close the file even if unlock fails
		l.file.Close()
		return fmt.Errorf("failed to release lock: %w", err)
	}

	// Close the file
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("failed to close lock file: %w", err)
	}

	l.file = nil
	return nil
}
