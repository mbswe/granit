# Restore Guide

This guide explains how to restore files from Granit backups, from simple file recovery to full system restores.

---

## Table of Contents

- [Understanding Snapshots](#understanding-snapshots)
- [Quick Restore](#quick-restore)
- [Restore from Current](#restore-from-current)
- [Restore from Specific Snapshot](#restore-from-specific-snapshot)
- [Restore Methods](#restore-methods)
- [Common Restore Scenarios](#common-restore-scenarios)
- [SSH Restore](#ssh-restore)
- [Advanced Restore](#advanced-restore)
- [Verification](#verification)

---

## Understanding Snapshots

### Snapshot Structure

When Granit creates backups, it stores them as snapshots:

```
/backup/my-job/
├── snapshots/
│   ├── 2026-02-17_120000/     # Snapshot from 12:00
│   ├── 2026-02-17_130000/     # Snapshot from 13:00
│   └── 2026-02-17_140000/     # Snapshot from 14:00
└── current -> snapshots/2026-02-17_140000    # Symlink to latest
```

### Key Concepts

- **Snapshot**: A complete copy of your data at a specific time
- **Current**: Symlink pointing to the most recent successful snapshot
- **Hard Links**: Unchanged files share disk space between snapshots
- **Atomic**: Each snapshot is complete and independent

### Why This Works

Each snapshot appears as a complete directory tree, even though unchanged files are hard-linked:

```bash
$ ls -l /backup/docs/snapshots/2026-02-17_140000/
drwxr-xr-x  user Documents/
-rw-r--r--  user report.pdf
-rw-r--r--  user notes.txt
```

You can browse any snapshot as if it's a normal directory!

---

## Quick Restore

### Restore a Single File (Latest Version)

```bash
# Copy file from current snapshot
cp /backup/my-job/current/Documents/report.pdf ~/Documents/
```

### Restore a Directory (Latest Version)

```bash
# Copy directory recursively
cp -a /backup/my-job/current/Documents ~/Documents.restored
```

### Restore to Original Location

```bash
# Restore file to original location
cp /backup/my-job/current/Documents/report.pdf ~/Documents/report.pdf

# Restore directory to original location
rsync -av /backup/my-job/current/Documents/ ~/Documents/
```

---

## Restore from Current

The `current` symlink always points to the most recent successful backup.

### View Current Snapshot

```bash
# See which snapshot is current
readlink /backup/my-job/current
# Output: snapshots/2026-02-17_140000

# List files in current snapshot
ls -lh /backup/my-job/current/
```

### Restore Single File

```bash
# Restore one file
cp /backup/my-job/current/path/to/file.txt ~/restored-file.txt

# Preserve timestamps and permissions
cp -p /backup/my-job/current/path/to/file.txt ~/file.txt
```

### Restore Directory

```bash
# Restore entire directory preserving attributes
cp -a /backup/my-job/current/Documents ~/Documents.restored

# Or use rsync for better control
rsync -av /backup/my-job/current/Documents/ ~/Documents.restored/
```

### Restore with Verification

```bash
# Restore and verify checksums
rsync -avc /backup/my-job/current/Documents/ ~/Documents.restored/
```

---

## Restore from Specific Snapshot

### List Available Snapshots

```bash
# List all snapshots (newest first)
ls -lt /backup/my-job/snapshots/
```

Output:
```
drwxr-xr-x  2026-02-17_140000/
drwxr-xr-x  2026-02-17_130000/
drwxr-xr-x  2026-02-17_120000/
drwxr-xr-x  2026-02-16_180000/
drwxr-xr-x  2026-02-15_120000/
```

### Find When File Was Last Good

```bash
# Check each snapshot for the file
for snapshot in /backup/my-job/snapshots/*; do
    if [ -f "$snapshot/Documents/report.pdf" ]; then
        echo "Found in: $(basename $snapshot)"
        ls -lh "$snapshot/Documents/report.pdf"
    fi
done
```

### Restore from Specific Date/Time

```bash
# Restore from specific snapshot
cp /backup/my-job/snapshots/2026-02-16_180000/Documents/report.pdf ~/report.pdf

# Or restore entire directory
rsync -av /backup/my-job/snapshots/2026-02-16_180000/Documents/ ~/Documents.restored/
```

### Compare Versions

```bash
# Compare current version with older version
diff /backup/my-job/current/Documents/report.pdf \
     /backup/my-job/snapshots/2026-02-16_180000/Documents/report.pdf

# Or use a visual diff tool
meld /backup/my-job/current/Documents/report.pdf \
     /backup/my-job/snapshots/2026-02-16_180000/Documents/report.pdf
```

---

## Restore Methods

### Method 1: Simple Copy (cp)

**Best for:** Single files, small directories

```bash
# Copy preserving attributes
cp -p /backup/my-job/current/file.txt ~/file.txt

# Copy directory recursively
cp -a /backup/my-job/current/Documents ~/Documents.restored
```

**Pros:**
- Simple and fast
- Preserves permissions with `-p` or `-a`
- Available on all systems

**Cons:**
- No progress indication
- No partial resume
- Copies all files (even if identical)

### Method 2: Rsync

**Best for:** Large directories, network restores, resumable transfers

```bash
# Basic rsync restore
rsync -av /backup/my-job/current/Documents/ ~/Documents.restored/

# With progress
rsync -av --progress /backup/my-job/current/Documents/ ~/Documents.restored/

# Resume interrupted restore
rsync -av --partial /backup/my-job/current/Documents/ ~/Documents.restored/
```

**Pros:**
- Shows progress
- Can resume interrupted transfers
- Only copies changed files
- Network-capable

**Cons:**
- Slightly more complex
- Requires rsync installed

**Recommended rsync flags:**
```bash
rsync -av \
  --progress \          # Show progress
  --partial \           # Keep partially transferred files
  --human-readable \    # Human-readable sizes
  --stats \             # Show statistics
  /backup/source/ /restore/dest/
```

### Method 3: Interactive File Manager

**Best for:** Browsing and selecting files visually

```bash
# Open file manager at snapshot location
nautilus /backup/my-job/current/           # GNOME
dolphin /backup/my-job/current/            # KDE
open /backup/my-job/current/               # macOS
explorer.exe /backup/my-job/current/       # Windows/WSL
```

Then drag and drop files as needed.

### Method 4: Mount as Read-Only

**Best for:** Browsing without risk of accidental changes

```bash
# Bind mount as read-only
sudo mkdir /mnt/backup-ro
sudo mount --bind /backup/my-job/current /mnt/backup-ro
sudo mount -o remount,ro /mnt/backup-ro

# Now browse safely
ls /mnt/backup-ro/

# Unmount when done
sudo umount /mnt/backup-ro
```

---

## Common Restore Scenarios

### Scenario 1: Accidentally Deleted File

**Problem:** Deleted a file and need it back

**Solution:**
```bash
# Find the file in latest backup
ls /backup/my-job/current/path/to/deleted/file.txt

# Restore it
cp /backup/my-job/current/path/to/deleted/file.txt ~/path/to/file.txt
```

### Scenario 2: Corrupted File

**Problem:** File exists but is corrupted

**Solution:**
```bash
# Compare with backup
diff ~/Documents/corrupted.txt /backup/my-job/current/Documents/corrupted.txt

# If backup is good, restore it
cp /backup/my-job/current/Documents/corrupted.txt ~/Documents/corrupted.txt
```

### Scenario 3: Recover Old Version

**Problem:** Need older version of a file (before recent changes)

**Solution:**
```bash
# Find file in snapshots
grep -r "search text" /backup/my-job/snapshots/*/Documents/file.txt

# Or browse snapshots by date
ls /backup/my-job/snapshots/

# Restore from specific date
cp /backup/my-job/snapshots/2026-02-15_120000/Documents/file.txt ~/file-old.txt
```

### Scenario 4: Restore Entire Directory After Disaster

**Problem:** Lost entire directory, need to restore everything

**Solution:**
```bash
# Restore from latest snapshot
rsync -av --progress /backup/my-job/current/Documents/ ~/Documents/

# Verify restoration
diff -r ~/Documents /backup/my-job/current/Documents/
```

### Scenario 5: Partial Restore (Only Specific Files)

**Problem:** Need only certain files from backup

**Solution:**
```bash
# Restore only PDF files
rsync -av --include='*.pdf' --exclude='*' \
  /backup/my-job/current/Documents/ ~/restored-pdfs/

# Restore only recent files (last 7 days)
find /backup/my-job/current/ -type f -mtime -7 -exec cp --parents {} ~/restored/ \;
```

### Scenario 6: Restore from Before Software Update

**Problem:** Software update broke things, need files from before update

**Solution:**
```bash
# Find snapshot from before update (e.g., 2 days ago)
ls -lt /backup/my-job/snapshots/ | head -10

# Restore from that snapshot
rsync -av /backup/my-job/snapshots/2026-02-15_120000/config/ ~/.config/
```

### Scenario 7: Selective File Restore

**Problem:** Restore only certain types of files

**Solution:**
```bash
# Restore only images
find /backup/my-job/current/Photos -name "*.jpg" -exec cp --parents {} ~/restored/ \;

# Restore only files modified in last week
find /backup/my-job/current/ -type f -mtime -7 | \
  rsync -av --files-from=- / ~/restored/
```

---

## SSH Restore

For backups stored on remote servers.

### Method 1: Direct Copy via SSH

```bash
# Copy single file from remote
scp user@host:/backup/my-job/current/Documents/file.txt ~/file.txt

# Copy directory from remote
scp -r user@host:/backup/my-job/current/Documents ~/Documents.restored
```

### Method 2: Rsync Over SSH

```bash
# Restore using rsync over SSH
rsync -av -e ssh user@host:/backup/my-job/current/Documents/ ~/Documents.restored/

# With progress and compression
rsync -avz --progress -e ssh \
  user@host:/backup/my-job/current/Documents/ \
  ~/Documents.restored/

# Using specific SSH key
rsync -av -e "ssh -i ~/.ssh/backup_key" \
  backup@nas:/backup/my-job/current/Documents/ \
  ~/Documents.restored/
```

### Method 3: Mount Remote via SSHFS

```bash
# Mount remote backup locally
mkdir ~/remote-backup
sshfs user@host:/backup/my-job ~/remote-backup

# Now access like local directory
cp ~/remote-backup/current/Documents/file.txt ~/file.txt

# Unmount when done
fusermount -u ~/remote-backup
```

### Method 4: Browse Remote with File Manager

Many file managers support SSH:

```
GNOME Files (Nautilus):
  - File → Connect to Server
  - ssh://user@host/backup/my-job

Dolphin (KDE):
  - fish://user@host/backup/my-job

WinSCP (Windows):
  - New Session → SSH protocol
```

---

## Advanced Restore

### Restore with Exclusions

```bash
# Restore everything except cache directories
rsync -av --exclude='.cache/' --exclude='*.tmp' \
  /backup/my-job/current/home/ ~/restored-home/
```

### Restore with Bandwidth Limit

```bash
# Limit to 1 MB/s (useful for remote restores)
rsync -av --bwlimit=1000 \
  user@host:/backup/my-job/current/data/ ~/data/
```

### Restore with Checksums

```bash
# Verify every file with checksum
rsync -avc /backup/my-job/current/Documents/ ~/Documents/
```

### Restore to Different Location

```bash
# Restore to staging location first
rsync -av /backup/my-job/current/Documents/ /staging/Documents/

# Test the restoration
# ... verify files are correct ...

# Then move to final location
mv /staging/Documents ~/Documents
```

### Incremental Restore

```bash
# Restore only files that don't exist in destination
rsync -av --ignore-existing \
  /backup/my-job/current/Documents/ ~/Documents/
```

### Restore with Time-based Selection

```bash
# Restore only files newer than a specific date
rsync -av --min-size=1K \
  --files-from=<(find /backup/my-job/current/ -newermt "2026-02-01" -type f) \
  / ~/restored/
```

---

## Verification

Always verify critical restores!

### Verify File Count

```bash
# Count files in backup
find /backup/my-job/current/Documents -type f | wc -l

# Count files in restored location
find ~/Documents.restored -type f | wc -l

# Should match
```

### Verify with Checksums

```bash
# Generate checksums from backup
cd /backup/my-job/current/Documents
find . -type f -exec md5sum {} \; > /tmp/backup-checksums.txt

# Generate checksums from restored files
cd ~/Documents.restored
find . -type f -exec md5sum {} \; > /tmp/restored-checksums.txt

# Compare
diff /tmp/backup-checksums.txt /tmp/restored-checksums.txt
```

### Verify with Rsync Dry-Run

```bash
# See what would be different
rsync -avcn /backup/my-job/current/Documents/ ~/Documents.restored/

# If output is empty, they're identical
```

### Verify Specific Files

```bash
# Compare specific file
cmp /backup/my-job/current/important.pdf ~/restored/important.pdf

# Check file size
ls -lh /backup/my-job/current/important.pdf ~/restored/important.pdf

# Check modification time
stat /backup/my-job/current/important.pdf
stat ~/restored/important.pdf
```

---

## Restore Best Practices

### 1. Test Restores Regularly

```bash
# Scheduled restore test (monthly)
0 0 1 * * /usr/local/bin/test-restore.sh
```

Example test script:
```bash
#!/bin/bash
# test-restore.sh

RESTORE_DIR=/tmp/restore-test-$(date +%Y%m%d)
mkdir -p "$RESTORE_DIR"

# Restore sample directory
rsync -av /backup/my-job/current/Documents/ "$RESTORE_DIR/"

# Verify
if diff -r "$RESTORE_DIR" ~/Documents/; then
    echo "✓ Restore test passed"
    rm -rf "$RESTORE_DIR"
    exit 0
else
    echo "✗ Restore test FAILED"
    exit 1
fi
```

### 2. Restore to Temporary Location First

Never restore directly over existing data:

```bash
# BAD: Restoring directly
rsync -av /backup/current/Documents/ ~/Documents/

# GOOD: Restore to temp first
rsync -av /backup/current/Documents/ /tmp/restored/
# ... verify ...
# ... then move to final location ...
```

### 3. Document Your Restore Process

Create a restore runbook:

```markdown
## Emergency Restore Procedure

1. Identify snapshot date needed
2. Mount backup location
3. Restore to /tmp/restore-YYYYMMDD/
4. Verify restored files
5. Stop affected services
6. Move restored files to production
7. Start services
8. Verify functionality
```

### 4. Keep Restore Commands Handy

Create restore cheat sheet:

```bash
# ~/.restore-commands.sh

# Restore documents
alias restore-docs='rsync -av /backup/docs/current/ ~/Documents/'

# Restore photos
alias restore-photos='rsync -av /backup/photos/current/ ~/Pictures/'

# List snapshots
alias list-snapshots='ls -lt /backup/docs/snapshots/'
```

### 5. Monitor Backup Integrity

```bash
# Check that backups are recent
find /backup/*/current -type l -mtime +1 -ls

# Check for corruption
rsync -avcn --dry-run /source/ /backup/current/
```

---

## Troubleshooting Restores

### "No such file or directory"

**Problem:** File doesn't exist in snapshot

**Solution:**
```bash
# Check if file exists in any snapshot
find /backup/my-job/snapshots/ -name "missing-file.txt"

# Maybe it was excluded?
grep "missing-file" ~/.config/granit/jobs.d/*.yaml
```

### "Permission denied"

**Problem:** Can't read backup files

**Solution:**
```bash
# Check permissions
ls -l /backup/my-job/current/

# Use sudo if needed
sudo cp /backup/my-job/current/file.txt ~/file.txt
sudo chown $USER:$USER ~/file.txt
```

### Restore is Very Slow

**Problem:** Taking too long to restore

**Solutions:**
```bash
# Use local backup if available
# Use rsync instead of cp
# Use --partial for resumable transfers
# Check disk I/O: iostat -x 1
```

### Restored Files Have Wrong Permissions

**Problem:** Permissions/ownership incorrect after restore

**Solution:**
```bash
# Restore with permissions
rsync -av /backup/current/ ~/restored/

# Fix ownership
sudo chown -R $USER:$USER ~/restored/

# Fix permissions
chmod -R u+rwX ~/restored/
```

---

## Next Steps

- **[Scheduling Guide](scheduling.md)** - Automate your backups
- **[Configuration Guide](configuration.md)** - Advanced backup config
- **[Usage Guide](usage.md)** - Day-to-day backup operations

---

## Quick Reference

**Restore latest version:**
```bash
cp /backup/my-job/current/path/to/file ~/file
```

**Restore old version:**
```bash
cp /backup/my-job/snapshots/2026-02-15_120000/path/to/file ~/file-old
```

**Restore directory:**
```bash
rsync -av /backup/my-job/current/Documents/ ~/Documents.restored/
```

**List snapshots:**
```bash
ls -lt /backup/my-job/snapshots/
```

**Compare versions:**
```bash
diff /backup/current/file /backup/snapshots/2026-02-15_120000/file
```

**Verify restore:**
```bash
rsync -avcn /backup/current/Documents/ ~/Documents.restored/
```

