# Configuration Guide

Granit uses YAML configuration files to define backup jobs. This guide covers all configuration options with detailed examples.

---

## Table of Contents

- [Quick Start with Init](#quick-start-with-init)
- [Configuration Structure](#configuration-structure)
- [Configuration Locations](#configuration-locations)
- [Global Defaults](#global-defaults)
- [Job Configuration](#job-configuration)
- [Destination Types](#destination-types)
- [Rsync Options](#rsync-options)
- [Retention Policies](#retention-policies)
- [Complete Examples](#complete-examples)

---

## Quick Start with Init

The easiest way to create a new backup job is using `granit init`:

```bash
# Create a new job configuration
granit init my-backup

# This creates ~/.config/granit/jobs.d/my-backup.yaml
```

The `init` command generates a template with:
- ✅ Your home directory in sources
- ✅ Sensible retention defaults (24h/7d/4w)
- ✅ Common exclude patterns
- ✅ Helpful comments explaining options
- ✅ SSH example (commented out)

**Generated template:**
```yaml
my-backup:
  sources:
    - /Users/you/Documents
    # - /Users/you/other-path
  
  destination:
    type: local
    path: /backup/my-backup
    
    # For SSH destination, use:
    # type: ssh
    # user: backup
    # host: nas.example.com
    # identity_file: ~/.ssh/backup_key
  
  retention:
    keep_hourly: 24    # Keep 24 hourly snapshots
    keep_daily: 7      # Keep 7 daily snapshots
    keep_weekly: 4     # Keep 4 weekly snapshots
  
  excludes:
    - "*.tmp"
    - ".cache/"
    - "node_modules/"
  
  rsync:
    delete: true       # Delete files removed from source
    hard_links: true   # Preserve hard links
```

After running `granit init`, you can:
1. Edit the generated file to customize paths and options
2. Run `granit validate` to check the configuration
3. Test with `granit run --dry-run my-backup`
4. Run the backup with `granit run my-backup`

For manual configuration, continue reading below.

---

## Configuration Structure

Granit uses a two-tier configuration system:

1. **Global defaults** (optional): `~/.config/granit/global.yaml`
2. **Job definitions**: `~/.config/granit/jobs.d/*.yaml`

Jobs inherit settings from global defaults but can override any value.

---

## Configuration Locations

### Default Location

```
~/.config/granit/
├── global.yaml          # Optional global defaults
└── jobs.d/              # Job definitions
    ├── documents.yaml
    ├── projects.yaml
    └── photos.yaml
```

### Custom Location

Set the `GRANIT_CONFIG_DIR` environment variable:

```bash
export GRANIT_CONFIG_DIR=/etc/granit
granit list
```

---

## Global Defaults

Global defaults are **optional** but useful for setting common values across all jobs.

### File: `~/.config/granit/global.yaml`

```yaml
defaults:
  # Retention policy applied to all jobs unless overridden
  retention:
    keep_hourly: 24    # Keep 24 hourly snapshots
    keep_daily: 7      # Keep 7 daily snapshots
    keep_weekly: 4     # Keep 4 weekly snapshots
  
  # Rsync options applied to all jobs unless overridden
  rsync:
    delete: true           # Delete files removed from source
    hard_links: true       # Preserve hard links
    acls: false            # Don't preserve ACLs
    xattrs: false          # Don't preserve extended attributes
    compress: false        # Don't compress during transfer
    numeric_ids: false     # Map user/group names
    one_file_system: true  # Don't cross filesystem boundaries
```

### Notes on Global Defaults

- Only **numeric values** (retention policies) are merged
- Boolean rsync options cannot be merged due to Go's limitation (false vs unset)
- Jobs can override any global default
- If `global.yaml` doesn't exist, that's fine—jobs use their own settings

---

## Job Configuration

Jobs are defined in `~/.config/granit/jobs.d/*.yaml`. Each file can contain one or more jobs.

### Basic Job Structure

```yaml
job-name:
  sources:
    - /path/to/source
  destination:
    type: local  # or ssh
    path: /path/to/backup
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
```

### Required Fields

| Field | Description |
|-------|-------------|
| `sources` | List of absolute paths to backup |
| `destination.type` | Destination type: `local` or `ssh` |
| `destination.path` | Destination path (absolute) |
| `retention.keep_*` | At least one retention value |

### Optional Fields

| Field | Description | Default |
|-------|-------------|---------|
| `excludes` | Patterns to exclude | `[]` |
| `rsync.*` | Rsync options | See below |

---

## Destination Types

### Local Destination

Backups are stored on the local filesystem.

```yaml
my-local-backup:
  sources:
    - /home/user/documents
    - /home/user/projects
  destination:
    type: local
    path: /mnt/backup/documents
  retention:
    keep_hourly: 24
    keep_daily: 14
    keep_weekly: 8
```

**Directory structure created:**
```
/mnt/backup/documents/
├── snapshots/
│   ├── 2026-02-17_120000/
│   ├── 2026-02-17_130000/
│   └── 2026-02-17_140000/
└── current -> snapshots/2026-02-17_140000
```

### SSH Destination

Backups are stored on a remote server via SSH.

```yaml
my-ssh-backup:
  sources:
    - /home/user/documents
  destination:
    type: ssh
    user: backup
    host: nas.example.com
    port: 22                              # Optional, default 22
    path: /volume1/backups/documents
    identity_file: ~/.ssh/backup_key      # Optional
    ssh_args:                             # Optional
      - "-o"
      - "StrictHostKeyChecking=no"
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
```

**SSH Requirements:**
- SSH key-based authentication must be set up
- User must have write permissions on the remote path
- Remote server must have `rsync` installed

**Testing SSH connection:**
```bash
ssh -i ~/.ssh/backup_key backup@nas.example.com "rsync --version"
```

---

## Rsync Options

Control how rsync behaves during backups.

### Available Options

```yaml
my-backup:
  sources:
    - /data
  destination:
    type: local
    path: /backup
  retention:
    keep_hourly: 24
  rsync:
    delete: true              # Delete files from backup if removed from source
    compress: false           # Compress data during transfer (useful for SSH)
    hard_links: true          # Preserve hard links within source
    acls: false               # Preserve ACLs (Linux/macOS)
    xattrs: false             # Preserve extended attributes
    numeric_ids: false        # Preserve numeric user/group IDs
    one_file_system: true     # Don't cross filesystem boundaries
    extra_args:               # Additional rsync arguments
      - "--exclude=*.tmp"
      - "--max-size=1G"
```

### Option Details

| Option | Rsync Flag | Description | Recommended |
|--------|------------|-------------|-------------|
| `delete` | `--delete` | Remove files in backup that don't exist in source | `true` for exact mirrors |
| `compress` | `-z` | Compress during transfer | `true` for SSH, `false` for local |
| `hard_links` | `-H` | Preserve hard links | `true` |
| `acls` | `-A` | Preserve ACLs | `false` unless needed |
| `xattrs` | `-X` | Preserve extended attributes | `false` unless needed |
| `numeric_ids` | `--numeric-ids` | Don't map uid/gid | `false` usually |
| `one_file_system` | `-x` | Stay on one filesystem | `true` usually |

### Common Rsync Configurations

**Exact mirror (delete removed files):**
```yaml
rsync:
  delete: true
  hard_links: true
```

**Safe backup (keep everything):**
```yaml
rsync:
  delete: false
  hard_links: true
```

**SSH backup (with compression):**
```yaml
rsync:
  delete: true
  compress: true
  hard_links: true
```

---

## Retention Policies

Retention policies determine how long snapshots are kept.

### Policy Fields

```yaml
retention:
  keep_hourly: 24    # Keep latest snapshot per hour for 24 hours
  keep_daily: 7      # Keep latest snapshot per day for 7 days
  keep_weekly: 4     # Keep latest snapshot per ISO week for 4 weeks
```

### How Retention Works

Granit uses **time bucketing**:

1. **Hourly**: Groups snapshots by hour (`YYYY-MM-DD_HH`)
   - Keeps the **latest** snapshot in each hour bucket
   - Keeps the most recent N hour buckets

2. **Daily**: Groups snapshots by day (`YYYY-MM-DD`)
   - Keeps the **latest** snapshot in each day bucket
   - Keeps the most recent N day buckets

3. **Weekly**: Groups snapshots by ISO week (`YYYY-Www`)
   - Keeps the **latest** snapshot in each week bucket
   - Keeps the most recent N week buckets

4. **Current**: The `current` symlink snapshot is **always protected**

### Retention Examples

#### Short-term (recent backups)
```yaml
retention:
  keep_hourly: 6     # Last 6 hours
  keep_daily: 3      # Last 3 days
  keep_weekly: 2     # Last 2 weeks
```
**Result:** ~11 snapshots, good for recently changed files

#### Standard (balanced)
```yaml
retention:
  keep_hourly: 24    # Last 24 hours
  keep_daily: 7      # Last week
  keep_weekly: 4     # Last month
```
**Result:** ~35 snapshots, good general purpose

#### Long-term (archival)
```yaml
retention:
  keep_hourly: 48    # Last 2 days
  keep_daily: 30     # Last month
  keep_weekly: 52    # Last year
```
**Result:** ~130 snapshots, good for compliance/history

#### Hourly only
```yaml
retention:
  keep_hourly: 168   # 7 days * 24 hours
  keep_daily: 0
  keep_weekly: 0
```
**Result:** One snapshot per hour for a week

### Understanding Space Usage

Thanks to hard-linking, space usage is efficient:

- **First snapshot**: Full size of source data
- **Subsequent snapshots**: Only changed files consume space
- **Unchanged files**: Share disk space via hard links

**Example:**
```
Source size: 100 GB
Snapshot 1:  100 GB (full copy)
Snapshot 2:  +5 GB (only 5 GB changed)
Snapshot 3:  +2 GB (only 2 GB changed)
Total:       107 GB (not 300 GB!)
```

---

## Exclude Patterns

Exclude patterns follow rsync's rules.

### Basic Excludes

```yaml
my-backup:
  sources:
    - /home/user
  destination:
    type: local
    path: /backup
  excludes:
    - ".cache/"              # Directories (trailing slash)
    - "*.tmp"                # File patterns
    - "*.log"
    - "node_modules/"
    - ".git/"
    - "__pycache__/"
  retention:
    keep_hourly: 24
```

### Advanced Excludes

```yaml
excludes:
  - "*.iso"                  # All ISO files
  - "*.vmdk"                 # Virtual machine disks
  - "/Downloads/"            # Specific directory (relative to source)
  - "Thumbs.db"              # Windows thumbnails
  - ".DS_Store"              # macOS metadata
  - "._*"                    # macOS resource forks
  - "desktop.ini"            # Windows folder config
```

### Common Exclude Patterns

**Development projects:**
```yaml
excludes:
  - "node_modules/"
  - ".git/"
  - "target/"         # Rust/Java
  - "build/"
  - "dist/"
  - "*.pyc"
  - "__pycache__/"
  - ".venv/"
```

**User home directory:**
```yaml
excludes:
  - ".cache/"
  - ".local/share/Trash/"
  - ".thumbnails/"
  - "Downloads/"
  - ".mozilla/firefox/*/Cache/"
  - ".config/google-chrome/*/Cache/"
```

**Media files:**
```yaml
excludes:
  - "*.iso"
  - "*.dmg"
  - "*.vmdk"
  - "*.avi"          # If backing up working files only
  - "*.mkv"
```

---

## Complete Examples

### Example 1: Simple Local Backup

**File:** `~/.config/granit/jobs.d/documents.yaml`

```yaml
documents-backup:
  sources:
    - /home/user/Documents
  destination:
    type: local
    path: /mnt/backup/documents
  excludes:
    - "*.tmp"
    - ".cache/"
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
  rsync:
    delete: true
    hard_links: true
```

### Example 2: SSH Backup to NAS

**File:** `~/.config/granit/jobs.d/nas-backup.yaml`

```yaml
nas-backup:
  sources:
    - /home/user/Photos
    - /home/user/Videos
  destination:
    type: ssh
    user: backup
    host: nas.home.local
    port: 22
    path: /volume1/backups/media
    identity_file: ~/.ssh/nas_backup_key
  excludes:
    - ".thumbnails/"
    - ".DS_Store"
    - "*.tmp"
  retention:
    keep_hourly: 12
    keep_daily: 30
    keep_weekly: 12
  rsync:
    delete: true
    compress: true
    hard_links: true
```

### Example 3: Multiple Jobs in One File

**File:** `~/.config/granit/jobs.d/all-backups.yaml`

```yaml
documents:
  sources:
    - /home/user/Documents
  destination:
    type: local
    path: /backup/documents
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
  excludes:
    - "*.tmp"

photos:
  sources:
    - /home/user/Photos
  destination:
    type: local
    path: /backup/photos
  retention:
    keep_hourly: 6
    keep_daily: 30
    keep_weekly: 52
  excludes:
    - ".thumbnails/"

projects:
  sources:
    - /home/user/projects
  destination:
    type: local
    path: /backup/projects
  retention:
    keep_hourly: 48
    keep_daily: 14
    keep_weekly: 8
  excludes:
    - "node_modules/"
    - ".git/"
    - "target/"
    - "build/"
```

### Example 4: Server Backup with Global Defaults

**File:** `~/.config/granit/global.yaml`

```yaml
defaults:
  retention:
    keep_hourly: 24
    keep_daily: 14
    keep_weekly: 8
  rsync:
    delete: true
    compress: false
    hard_links: true
```

**File:** `~/.config/granit/jobs.d/server.yaml`

```yaml
# Inherits retention and rsync from global.yaml
web-data:
  sources:
    - /var/www
  destination:
    type: local
    path: /backup/web-data
  excludes:
    - "*.log"
    - ".cache/"

# Override retention for database backups
database:
  sources:
    - /var/lib/postgresql/backups
  destination:
    type: local
    path: /backup/database
  retention:
    keep_hourly: 48    # Keep more history for databases
    keep_daily: 30
    keep_weekly: 52
```

### Example 5: Workstation Full Backup

**File:** `~/.config/granit/jobs.d/workstation.yaml`

```yaml
full-backup:
  sources:
    - /home/user
  destination:
    type: ssh
    user: backup
    host: backup-server.company.com
    path: /backups/workstations/john-laptop
    identity_file: ~/.ssh/backup_key
  excludes:
    # Caches
    - ".cache/"
    - ".local/share/Trash/"
    - ".thumbnails/"
    
    # Browser caches
    - ".mozilla/firefox/*/Cache/"
    - ".config/google-chrome/*/Cache/"
    - ".config/chromium/*/Cache/"
    
    # Development
    - "node_modules/"
    - ".git/"
    - "target/"
    - "build/"
    - "dist/"
    - "__pycache__/"
    - ".venv/"
    
    # Large files
    - "Downloads/*.iso"
    - "Downloads/*.dmg"
    - "*.vmdk"
    
    # Temporary
    - "*.tmp"
    - "*.temp"
    - ".DS_Store"
    - "Thumbs.db"
  
  retention:
    keep_hourly: 24
    keep_daily: 14
    keep_weekly: 12
  
  rsync:
    delete: true
    compress: true
    hard_links: true
    one_file_system: true
```

---

## Validation

Always validate your configuration before running backups:

```bash
granit validate
```

This checks:
- ✓ YAML syntax is correct
- ✓ Required fields are present
- ✓ Paths are absolute
- ✓ Retention values are non-negative
- ✓ rsync is available in PATH
- ✓ SSH destinations are reachable (warning if not)

---

## Tips and Best Practices

### 1. Start with Conservative Retention

Begin with shorter retention periods and increase as needed:
```yaml
retention:
  keep_hourly: 12
  keep_daily: 7
  keep_weekly: 4
```

### 2. Use Separate Jobs for Different Data

Different data types need different retention:
- **Documents**: Long retention (30d/52w)
- **Media**: Medium retention (7d/12w)
- **Cache/Build**: Short retention (24h/3d)

### 3. Exclude Aggressively

Excluding unnecessary files saves:
- Backup time
- Disk space
- Network bandwidth (SSH)

### 4. Test SSH Connections First

Before configuring SSH backup, test manually:
```bash
ssh -i ~/.ssh/backup_key user@host "mkdir -p /backup/test && ls -la /backup"
```

### 5. Monitor Backup Size

Check snapshot sizes regularly:
```bash
du -sh /backup/snapshots/*
```

### 6. Use Compression for SSH

SSH backups benefit from compression:
```yaml
rsync:
  compress: true
```

### 7. Don't Use Compression for Local

Local backups are faster without compression:
```yaml
rsync:
  compress: false
```

---

## Next Steps

- **[Usage Guide](usage.md)** - Learn how to run backups
- **[Restore Guide](restore.md)** - Learn how to restore files
- **[Scheduling Guide](scheduling.md)** - Set up automated backups
- **[Troubleshooting](troubleshooting.md)** - Fix common issues

---

**See also:**
- [Rsync manual](https://linux.die.net/man/1/rsync)
- [YAML syntax guide](https://yaml.org/spec/1.2.2/)

