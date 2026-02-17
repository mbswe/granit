# Usage Guide

This guide covers all aspects of using Granit for backups, from basic commands to advanced workflows.

---

## Table of Contents

- [Quick Start](#quick-start)
- [Basic Commands](#basic-commands)
- [Running Backups](#running-backups)
- [Pruning Snapshots](#pruning-snapshots)
- [Listing Jobs](#listing-jobs)
- [Dry-Run Mode](#dry-run-mode)
- [Verbose Output](#verbose-output)
- [Exit Codes](#exit-codes)
- [Common Workflows](#common-workflows)

---

## Quick Start

### 1. Install Granit

```bash
# Build from source
cd /path/to/granit
make build
sudo make install

# Or build manually
go build -o granit ./cmd/granit
sudo cp granit /usr/local/bin/
```

### 2. Create Configuration

```bash
# Create a new backup job with one command
granit init my-backup

# This creates ~/.config/granit/jobs.d/my-backup.yaml with a template
```

Alternatively, create manually:

```bash
mkdir -p ~/.config/granit/jobs.d

cat > ~/.config/granit/jobs.d/my-backup.yaml <<EOF
my-backup:
  sources:
    - $HOME/Documents
  destination:
    type: local
    path: /backup/documents
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
  excludes:
    - "*.tmp"
    - ".cache/"
EOF
```

### 3. Validate Configuration

```bash
granit validate
```

### 4. Run First Backup

```bash
granit run my-backup
```

### 5. Check Snapshots

```bash
ls -l /backup/documents/current
ls /backup/documents/snapshots/
```

---

## Basic Commands

### Initialize New Job

```bash
granit init [name]
```

Create a new job configuration file with sensible defaults.

**Examples:**
```bash
# Create job with default name "my-backup"
granit init

# Create job with custom name
granit init documents

# Create with custom config directory
GRANIT_CONFIG_DIR=/etc/granit granit init server-backup
```

**Output:**
```
✓ Created job configuration: ~/.config/granit/jobs.d/documents.yaml

Next steps:
  1. Edit the configuration: ~/.config/granit/jobs.d/documents.yaml
  2. Validate: granit validate
  3. Test run: granit run --dry-run documents
  4. Run backup: granit run documents
```

The generated template includes:
- Personalized paths (using your home directory)
- Sensible retention defaults (24h/7d/4w)
- Common exclude patterns
- Helpful comments explaining each option
- SSH destination example (commented out)

### Show Help

```bash
granit help
```

Output:
```
granit - incremental rsync snapshot backups

Usage:
  granit <command> [flags] [args]

Commands:
  init [name]   Create a new job configuration file
  run [job]     Run backups for all jobs or a specific job
  list          List all configured jobs with details
  prune [job]   Remove old snapshots per retention policy
  validate      Validate configuration and check dependencies
  version       Show version information
  help          Show this help message
```

### Show Version

```bash
granit version
```

Output:
```
granit version 1.0.0
```

### Validate Configuration

```bash
granit validate
```

Output (success):
```
✓ Configuration is valid
✓ Found 3 job(s):
  - documents-backup
  - photos-backup
  - projects-backup
✓ rsync is available: /usr/bin/rsync
```

Output (with errors):
```
✗ Configuration errors:
  Job "bad-job": missing required field: sources
  Job "test": destination path must be absolute: backup/test
```

---

## Running Backups

### Run All Jobs

```bash
granit run
```

Output:
```
Running 3 job(s)...

Starting job: documents-backup
  Creating snapshot: 2026-02-17_143045
  Hard-linking to previous snapshot: 2026-02-17_133000
  Running rsync...
  Rsync completed
✓ Job completed successfully: documents-backup

Starting job: photos-backup
  Creating snapshot: 2026-02-17_143047
  No previous snapshot (first backup)
  Running rsync...
  Rsync completed
✓ Job completed successfully: photos-backup

Starting job: projects-backup
  Creating snapshot: 2026-02-17_143050
  Hard-linking to previous snapshot: 2026-02-17_120000
  Running rsync...
  Rsync completed
✓ Job completed successfully: projects-backup

======================================================================
✓ All 3 job(s) completed successfully
```

### Run Specific Job

```bash
granit run documents-backup
```

Output:
```
Running job: documents-backup

Starting job: documents-backup
  Creating snapshot: 2026-02-17_143045
  Hard-linking to previous snapshot: 2026-02-17_133000
  Running rsync...
  Rsync completed
✓ Job completed successfully: documents-backup
```

### Run with Verbose Output

```bash
granit run -v documents-backup
```

Output:
```
Running job: documents-backup

Starting job: documents-backup
  Lock acquired
  Creating snapshot: 2026-02-17_143045
  Hard-linking to previous snapshot: 2026-02-17_133000
  Running rsync...
  Command: rsync -a -v -H --link-dest=/backup/documents/snapshots/2026-02-17_133000 --exclude=*.tmp --exclude=.cache/ /home/user/Documents /backup/documents/snapshots/2026-02-17_143045.incomplete
  Rsync output:
sending incremental file list
Documents/
Documents/report.pdf
Documents/notes.txt
...
  Snapshot finalized
  Current symlink updated
✓ Job completed successfully: documents-backup
```

### Run in Quiet Mode

```bash
granit run -q documents-backup
```

Output (only on error):
```
(no output if successful)
```

---

## Pruning Snapshots

Pruning removes old snapshots according to retention policies.

### Prune All Jobs

```bash
granit prune
```

Output:
```
Pruning 3 job(s)...

Pruning job: documents-backup
  Current snapshot: 2026-02-17_143045
  Found 25 snapshot(s)
  Retention policy: 24h/7d/4w
  Keeping 15 snapshot(s)
  Deleting 10 old snapshot(s)...
    Removing: 2026-02-10_120000
    Removing: 2026-02-09_120000
    ...
✓ Pruning completed for: documents-backup

Pruning job: photos-backup
  Current snapshot: 2026-02-17_143047
  Found 10 snapshot(s)
  Retention policy: 12h/30d/12w
  Keeping 10 snapshot(s)
  No snapshots to delete
✓ Pruning completed for: photos-backup

Pruning job: projects-backup
  Current snapshot: 2026-02-17_143050
  Found 30 snapshot(s)
  Retention policy: 48h/14d/8w
  Keeping 22 snapshot(s)
  Deleting 8 old snapshot(s)...
    Removing: 2026-01-15_120000
    ...
✓ Pruning completed for: projects-backup

✓ All jobs pruned successfully
```

### Prune Specific Job

```bash
granit prune documents-backup
```

Output:
```
Pruning job: documents-backup
  Current snapshot: 2026-02-17_143045
  Found 25 snapshot(s)
  Retention policy: 24h/7d/4w
  Keeping 15 snapshot(s)
  Deleting 10 old snapshot(s)...
    Removing: 2026-02-10_120000
    Removing: 2026-02-09_120000
    Removing: 2026-02-08_120000
    ...
✓ Pruning completed for: documents-backup
```

### When to Prune

**Option 1: After each backup**
```bash
granit run && granit prune
```

**Option 2: Scheduled separately**
```bash
# In crontab - run backups hourly, prune daily
0 * * * * /usr/local/bin/granit run
0 2 * * * /usr/local/bin/granit prune
```

**Option 3: Manual as needed**
```bash
# Check disk space
df -h /backup

# Prune if needed
granit prune
```

---

## Listing Jobs

### List All Jobs

```bash
granit list
```

Output:
```
Configured Jobs (3):
======================================================================

📦 documents-backup
----------------------------------------------------------------------
  Sources: 1 path(s)
  Destination: /backup/documents (local)
  Retention: 24h / 7d / 4w
  Excludes: 2 pattern(s)

📦 photos-backup
----------------------------------------------------------------------
  Sources: 2 path(s)
  Destination: backup@nas.local:/volume1/backups/photos (SSH)
  Retention: 12h / 30d / 12w
  Excludes: 3 pattern(s)

📦 projects-backup
----------------------------------------------------------------------
  Sources: 1 path(s)
  Destination: /mnt/external/backups/projects (local)
  Retention: 48h / 14d / 8w

Use -v/--verbose for more details
```

### List with Verbose Details

```bash
granit list -v
```

Output:
```
Configured Jobs (3):
======================================================================

📦 documents-backup
----------------------------------------------------------------------
  Sources: 1 path(s)
    • /home/user/Documents
  Destination: /backup/documents (local)
  Retention: 24h / 7d / 4w
  Excludes: 2 pattern(s)
    • *.tmp
    • .cache/
  Rsync: delete, hard-links

📦 photos-backup
----------------------------------------------------------------------
  Sources: 2 path(s)
    • /home/user/Photos
    • /home/user/Videos
  Destination: backup@nas.local:/volume1/backups/photos (SSH)
    Port: 22
    Identity: ~/.ssh/nas_backup_key
  Retention: 12h / 30d / 12w
  Excludes: 3 pattern(s)
    • .thumbnails/
    • .DS_Store
    • *.tmp
  Rsync: delete, compress, hard-links

📦 projects-backup
----------------------------------------------------------------------
  Sources: 1 path(s)
    • /home/user/projects
  Destination: /mnt/external/backups/projects (local)
  Retention: 48h / 14d / 8w
  Excludes: 5 pattern(s)
    • node_modules/
    • .git/
    • target/
    • build/
    • dist/
  Rsync: delete, hard-links
```

### List Just Job Names

```bash
granit list -q
```

Output:
```
documents-backup
photos-backup
projects-backup
```

---

## Dry-Run Mode

Preview what would happen without making changes.

### Dry-Run for All Jobs

```bash
granit run --dry-run
```

Output:
```
🔍 DRY RUN MODE - No changes will be made

Running 3 job(s)...

Starting job: documents-backup
  [dry-run] Would acquire lock: /backup/documents/snapshots/.lock
  Creating snapshot: 2026-02-17_143045
  [dry-run] Would create directory: /backup/documents/snapshots/2026-02-17_143045.incomplete
  Hard-linking to previous snapshot: 2026-02-17_133000
  Running rsync...
  Rsync completed
  [dry-run] Would rename: 2026-02-17_143045.incomplete -> 2026-02-17_143045
  [dry-run] Would update current symlink
✓ Job completed (dry-run): documents-backup

...
```

### Dry-Run for Specific Job

```bash
granit run --dry-run documents-backup
```

### Dry-Run with Verbose

```bash
granit run --dry-run -v documents-backup
```

Shows rsync output in dry-run mode:
```
  Command: rsync -a -v -H --dry-run --link-dest=...
  Rsync output:
  (list of files that would be copied)
```

---

## Verbose Output

Get detailed information about what's happening.

### Verbose Run

```bash
granit run -v my-backup
```

Shows:
- Lock acquisition
- Directory creation
- Exact rsync command
- Full rsync output
- Snapshot finalization steps
- Symlink updates

### Verbose List

```bash
granit list -v
```

Shows:
- All source paths
- Full destination details
- All exclude patterns
- All rsync options

### Verbose Prune

```bash
granit prune -v my-backup
```

Shows:
- Which snapshots are kept
- Why snapshots are kept (hourly/daily/weekly)
- Which snapshots are deleted

---

## Exit Codes

Granit uses meaningful exit codes for scripting.

| Exit Code | Meaning | Example |
|-----------|---------|---------|
| 0 | Success | All operations completed successfully |
| 1 | Failure | Job failed, backup incomplete |
| 2 | Config Error | Invalid configuration, missing files |

### Using Exit Codes in Scripts

**Check if backup succeeded:**
```bash
#!/bin/bash
if granit run my-backup; then
    echo "Backup successful"
    granit prune my-backup
else
    echo "Backup failed!"
    exit 1
fi
```

**Send notification on failure:**
```bash
#!/bin/bash
granit run || mail -s "Backup Failed" admin@example.com <<< "Backup failed at $(date)"
```

**Validate before running:**
```bash
#!/bin/bash
if ! granit validate; then
    echo "Invalid configuration!"
    exit 2
fi

granit run
```

---

## Common Workflows

### Workflow 0: First-Time Setup

For setting up your first backup:

```bash
# Step 1: Initialize a new backup job
granit init my-documents

# Step 2: Edit the configuration (customize paths, excludes, etc.)
vim ~/.config/granit/jobs.d/my-documents.yaml

# Step 3: Validate the configuration
granit validate

# Step 4: Preview what will be backed up
granit run --dry-run my-documents

# Step 5: Run first backup
granit run my-documents

# Step 6: Verify the backup
ls -l /backup/my-documents/current
du -sh /backup/my-documents/snapshots/*

# Step 7: Set up scheduling (optional)
crontab -e
# Add: 0 * * * * /usr/local/bin/granit run -q my-documents
```

### Workflow 1: Manual Backups

For occasional manual backups:

```bash
# Check configuration
granit validate

# Preview what will happen
granit run --dry-run my-backup

# Run the backup
granit run my-backup

# Check the result
ls -lh /backup/snapshots/
```

### Workflow 2: Scheduled Backups

For automated hourly backups:

```bash
# Add to crontab
crontab -e

# Run every hour
0 * * * * /usr/local/bin/granit run -q >> /var/log/granit.log 2>&1

# Prune old snapshots daily at 2 AM
0 2 * * * /usr/local/bin/granit prune -q >> /var/log/granit-prune.log 2>&1
```

### Workflow 3: Pre-Flight Checks

Before important operations:

```bash
#!/bin/bash
# pre-backup-check.sh

echo "Checking configuration..."
if ! granit validate; then
    echo "Configuration invalid!"
    exit 2
fi

echo "Checking disk space..."
df -h /backup | grep -v Filesystem | awk '{if ($5 > 90) exit 1}'
if [ $? -ne 0 ]; then
    echo "Disk space low!"
    exit 1
fi

echo "Running backup..."
granit run

echo "Pruning old snapshots..."
granit prune

echo "Backup complete!"
```

### Workflow 4: Multiple Destinations

Backup to multiple locations:

```bash
#!/bin/bash
# backup-everywhere.sh

echo "Backing up to local disk..."
granit run local-backup

echo "Backing up to NAS..."
granit run nas-backup

echo "Backing up to cloud..."
granit run cloud-backup

if [ $? -eq 0 ]; then
    echo "All backups completed successfully!"
else
    echo "Some backups failed!"
    exit 1
fi
```

### Workflow 5: Backup Before System Maintenance

```bash
#!/bin/bash
# pre-maintenance-backup.sh

echo "Running full backup before maintenance..."
granit run -v > /tmp/backup-$(date +%Y%m%d-%H%M%S).log 2>&1

if [ $? -eq 0 ]; then
    echo "Backup successful! Safe to proceed with maintenance."
else
    echo "Backup FAILED! DO NOT proceed with maintenance."
    exit 1
fi
```

### Workflow 6: Monitoring Backups

Check backup status:

```bash
#!/bin/bash
# check-backups.sh

for job in $(granit list -q); do
    echo "Checking $job..."
    
    # Get current snapshot
    current=$(readlink /backup/$job/current 2>/dev/null)
    
    if [ -z "$current" ]; then
        echo "  ✗ No current snapshot!"
        continue
    fi
    
    # Check age
    snapshot_time=$(basename "$current" | cut -d_ -f1-2)
    snapshot_epoch=$(date -d "$snapshot_time" +%s 2>/dev/null)
    current_epoch=$(date +%s)
    age_hours=$(( (current_epoch - snapshot_epoch) / 3600 ))
    
    if [ $age_hours -gt 24 ]; then
        echo "  ✗ Last backup is $age_hours hours old!"
    else
        echo "  ✓ Last backup: $age_hours hours ago"
    fi
done
```

---

## Performance Tips

### 1. Use Local Disks for Destination

Local disks are much faster than network storage:
```
Local SSD:    500 MB/s
Local HDD:    150 MB/s
Gigabit NFS:   50 MB/s
Gigabit SSH:   30 MB/s
```

### 2. Enable Compression for SSH

```yaml
rsync:
  compress: true  # For SSH backups
```

### 3. Exclude Large Unnecessary Files

```yaml
excludes:
  - "*.iso"
  - "*.vmdk"
  - "node_modules/"
```

### 4. Use one_file_system

Prevent crossing mount points:
```yaml
rsync:
  one_file_system: true
```

### 5. Run During Off-Hours

Schedule backups when system is idle:
```bash
# 2 AM daily
0 2 * * * /usr/local/bin/granit run
```

---

## Troubleshooting

### Backup is Slow

**Check:** Are you using compression on local backups?
```yaml
rsync:
  compress: false  # Should be false for local
```

**Check:** Are you backing up large files that change?
```bash
# Find large files in your source
find /path/to/source -type f -size +1G
```

### Permission Denied

**Check:** Does the destination directory exist and have correct permissions?
```bash
ls -ld /backup/my-backup
# Should show write permissions
```

**For SSH:** Does the remote user have write access?
```bash
ssh user@host "mkdir -p /backup/test && rm -rf /backup/test"
```

### Out of Disk Space

**Check:** Current disk usage
```bash
df -h /backup
```

**Fix:** Prune old snapshots
```bash
granit prune
```

**Or:** Reduce retention period in config

### Lock Already Acquired

**Error:** `failed to acquire lock: lock already held`

**Cause:** Another backup is running or didn't clean up

**Fix:** Check if backup is actually running:
```bash
ps aux | grep granit
```

If not running, remove stale lock:
```bash
rm /backup/snapshots/.lock
```

---

## Next Steps

- **[Restore Guide](restore.md)** - Learn how to restore files
- **[Scheduling Guide](scheduling.md)** - Set up automated backups
- **[Configuration Guide](configuration.md)** - Advanced configuration
- **[Troubleshooting Guide](troubleshooting.md)** - Fix issues

---

**Quick Reference:**

```bash
# Create new backup job
granit init my-backup

# Run backup
granit run my-backup

# Preview changes
granit run --dry-run my-backup

# See details
granit run -v my-backup

# Remove old snapshots
granit prune my-backup

# List all jobs
granit list

# Validate config
granit validate
```

