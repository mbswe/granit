// Package runner orchestrates the backup job execution.
package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/magnus/granit/internal/config"
	"github.com/magnus/granit/internal/destination"
	"github.com/magnus/granit/internal/lock"
	"github.com/magnus/granit/internal/retention"
	"github.com/magnus/granit/internal/rsync"
	"github.com/magnus/granit/internal/snapshot"
)

// Runner executes backup jobs.
type Runner struct {
	config  *config.Config
	DryRun  bool
	Verbose bool
	Quiet   bool
}

// New creates a new Runner with the given configuration.
func New(cfg *config.Config) *Runner {
	return &Runner{config: cfg}
}

// printf prints formatted output unless in quiet mode
func (r *Runner) printf(format string, args ...interface{}) {
	if !r.Quiet {
		fmt.Printf(format, args...)
	}
}

// vprintf prints formatted output only in verbose mode
func (r *Runner) vprintf(format string, args ...interface{}) {
	if r.Verbose && !r.Quiet {
		fmt.Printf(format, args...)
	}
}

// RunJob executes a single backup job by name.
func (r *Runner) RunJob(jobName string) error {
	job, exists := r.config.Jobs[jobName]
	if !exists {
		return fmt.Errorf("job %q not found", jobName)
	}

	r.printf("Starting job: %s\n", jobName)

	// Create destination
	dest, err := destination.New(job.Destination)
	if err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}

	// Ensure snapshots directory exists
	if err := dest.EnsureSnapshotDir(); err != nil {
		return fmt.Errorf("failed to ensure snapshots directory: %w", err)
	}

	// Acquire lock
	lockPath := filepath.Join(dest.GetSnapshotsPath(), ".lock")

	if r.DryRun {
		r.vprintf("  [dry-run] Would acquire lock: %s\n", lockPath)
	} else {
		jobLock, err := lock.Acquire(jobName, lockPath)
		if err != nil {
			return fmt.Errorf("failed to acquire lock: %w", err)
		}
		defer jobLock.Release()
		r.vprintf("  Lock acquired\n")
	}

	// Generate snapshot name
	snapshotName := snapshot.GenerateName()
	incompleteName := snapshot.MakeIncompleteName(snapshotName)

	r.printf("  Creating snapshot: %s\n", snapshotName)

	// Get path to incomplete snapshot
	incompletePath := filepath.Join(dest.GetSnapshotsPath(), incompleteName)

	if r.DryRun {
		r.vprintf("  [dry-run] Would create directory: %s\n", incompletePath)
	} else {
		// Create incomplete snapshot directory
		if err := os.MkdirAll(incompletePath, 0755); err != nil {
			return fmt.Errorf("failed to create snapshot directory: %w", err)
		}
	}

	// Get previous snapshot for hard-linking
	prevSnapshot, err := dest.GetCurrentTarget()
	if err != nil {
		return fmt.Errorf("failed to get previous snapshot: %w", err)
	}

	// Build rsync command
	rsyncCmd := rsync.NewCommand(job.Sources, incompletePath, job.RsyncOpts).
		WithExcludes(job.Excludes)

	// Add link-dest if we have a previous snapshot
	if prevSnapshot != "" {
		prevPath := filepath.Join(dest.GetSnapshotsPath(), prevSnapshot)
		rsyncCmd = rsyncCmd.WithLinkDest(prevPath)
		r.printf("  Hard-linking to previous snapshot: %s\n", prevSnapshot)
	} else {
		r.printf("  No previous snapshot (first backup)\n")
	}

	// Enable dry-run for rsync if needed
	if r.DryRun {
		rsyncCmd = rsyncCmd.WithDryRun(true)
	}

	// Execute rsync
	r.printf("  Running rsync...\n")
	if r.Verbose {
		r.printf("  Command: %s\n", rsyncCmd.String())
	}

	output, err := rsyncCmd.Execute()
	if err != nil {
		// Cleanup incomplete snapshot on failure (unless dry-run)
		if !r.DryRun {
			os.RemoveAll(incompletePath)
		}
		return fmt.Errorf("rsync failed: %w", err)
	}

	if r.Verbose {
		r.printf("  Rsync output:\n%s\n", string(output))
	} else {
		r.printf("  Rsync completed\n")
	}

	if r.DryRun {
		r.printf("  [dry-run] Would rename: %s -> %s\n", incompleteName, snapshotName)
		r.printf("  [dry-run] Would update current symlink\n")
		r.printf("✓ Job completed (dry-run): %s\n", jobName)
		return nil
	}

	// Rename incomplete to final name (atomic)
	finalPath := filepath.Join(dest.GetSnapshotsPath(), snapshotName)
	if err := os.Rename(incompletePath, finalPath); err != nil {
		return fmt.Errorf("failed to finalize snapshot: %w", err)
	}

	r.vprintf("  Snapshot finalized\n")

	// Update current symlink
	if err := dest.UpdateCurrentSymlink(snapshotName); err != nil {
		return fmt.Errorf("failed to update current symlink: %w", err)
	}

	r.vprintf("  Current symlink updated\n")
	r.printf("✓ Job completed successfully: %s\n", jobName)

	return nil
}

// RunAll executes all configured jobs.
func (r *Runner) RunAll() error {
	if r.config == nil || len(r.config.Jobs) == 0 {
		return fmt.Errorf("no jobs configured")
	}

	r.printf("Running %d job(s)...\n\n", len(r.config.Jobs))

	var failures []string
	successCount := 0

	for jobName := range r.config.Jobs {
		if err := r.RunJob(jobName); err != nil {
			fmt.Printf("✗ Job failed: %s - %v\n\n", jobName, err)
			failures = append(failures, jobName)
		} else {
			successCount++
			r.printf("\n")
		}
	}

	// Summary
	if !r.Quiet {
		fmt.Println(strings.Repeat("=", 70))
		if len(failures) > 0 {
			fmt.Printf("Summary: %d succeeded, %d failed\n", successCount, len(failures))
			for _, name := range failures {
				fmt.Printf("  ✗ %s\n", name)
			}
		} else {
			fmt.Printf("✓ All %d job(s) completed successfully\n", successCount)
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d job(s) failed", len(failures))
	}

	return nil
}

// PruneJob runs retention pruning for a job without creating a new snapshot.
func (r *Runner) PruneJob(jobName string) error {
	job, exists := r.config.Jobs[jobName]
	if !exists {
		return fmt.Errorf("job %q not found", jobName)
	}

	fmt.Printf("Pruning job: %s\n", jobName)

	// Create destination
	dest, err := destination.New(job.Destination)
	if err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}

	// Get current snapshot
	currentSnapshot, err := dest.GetCurrentTarget()
	if err != nil {
		return fmt.Errorf("failed to get current snapshot: %w", err)
	}

	if currentSnapshot == "" {
		fmt.Println("  No current snapshot, nothing to prune")
		return nil
	}

	fmt.Printf("  Current snapshot: %s\n", currentSnapshot)

	// List all snapshots
	snapshotNames, err := dest.ListSnapshots()
	if err != nil {
		return fmt.Errorf("failed to list snapshots: %w", err)
	}

	if len(snapshotNames) == 0 {
		fmt.Println("  No snapshots found")
		return nil
	}

	fmt.Printf("  Found %d snapshot(s)\n", len(snapshotNames))

	// Parse snapshots
	var snapshots []retention.Snapshot
	for _, name := range snapshotNames {
		snap, err := retention.ParseSnapshotName(name)
		if err != nil {
			fmt.Printf("  Warning: skipping invalid snapshot name: %s\n", name)
			continue
		}
		snapshots = append(snapshots, *snap)
	}

	// Calculate keep set
	policy := retention.Policy{
		KeepHourly: job.Retention.KeepHourly,
		KeepDaily:  job.Retention.KeepDaily,
		KeepWeekly: job.Retention.KeepWeekly,
	}

	keepList := retention.CalculateKeepSet(snapshots, policy, currentSnapshot)
	keepSet := make(map[string]bool)
	for _, name := range keepList {
		keepSet[name] = true
	}

	fmt.Printf("  Retention policy: %dh/%dd/%dw\n",
		policy.KeepHourly, policy.KeepDaily, policy.KeepWeekly)
	fmt.Printf("  Keeping %d snapshot(s)\n", len(keepList))

	// Determine which to delete
	var toDelete []string
	for _, name := range snapshotNames {
		if !keepSet[name] {
			toDelete = append(toDelete, name)
		}
	}

	if len(toDelete) == 0 {
		fmt.Println("  No snapshots to delete")
		return nil
	}

	fmt.Printf("  Deleting %d old snapshot(s)...\n", len(toDelete))

	// Delete old snapshots
	for _, name := range toDelete {
		fmt.Printf("    Removing: %s\n", name)
		if err := dest.RemoveSnapshot(name); err != nil {
			return fmt.Errorf("failed to remove snapshot %q: %w", name, err)
		}
	}

	fmt.Printf("✓ Pruning completed for: %s\n", jobName)
	return nil
}

// PruneAll runs retention pruning for all jobs.
func (r *Runner) PruneAll() error {
	if r.config == nil || len(r.config.Jobs) == 0 {
		return fmt.Errorf("no jobs configured")
	}

	r.printf("Pruning %d job(s)...\n\n", len(r.config.Jobs))

	var failures []string

	for jobName := range r.config.Jobs {
		if err := r.PruneJob(jobName); err != nil {
			fmt.Printf("✗ Prune failed: %s - %v\n\n", jobName, err)
			failures = append(failures, jobName)
		} else {
			fmt.Println()
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d job(s) failed: %v", len(failures), failures)
	}

	fmt.Println("✓ All jobs pruned successfully")
	return nil
}
