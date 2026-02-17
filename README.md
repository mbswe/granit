# granit

**Hourly rsync snapshot backups with hard-linked incremental snapshots.**

## Overview

`granit` is a small, reliable backup tool that creates timestamped snapshot directories using rsync and hard links for space-efficient incremental backups. It's designed to run hourly via cron, systemd timers, or launchd.

### Key Features

- **Space-efficient snapshots**: Uses rsync's `--link-dest` to hard-link unchanged files
- **Local and SSH destinations**: Back up to local NAS mounts or remote servers
- **Atomic operations**: Snapshots are created in `.incomplete` directories and atomically renamed on success
- **Retention policies**: Configurable hourly, daily, and weekly snapshot retention
- **Safe concurrency**: File locking prevents overlapping runs
- **YAML configuration**: Simple, declarative config files

## Installation

### Build from Source

```bash
# From the project directory
cd /path/to/granit
make build

# Or build manually
go build -o granit ./cmd/granit
```

### Install to System

```bash
# Install to /usr/local/bin (requires sudo)
make install

# Or copy manually
sudo cp granit /usr/local/bin/
```

### Verify Installation

```bash
granit version
```

## Quick Start

### 1. Create Your First Backup Job

```bash
# Create a new job configuration
granit init my-backup

# This creates ~/.config/granit/jobs.d/my-backup.yaml
```

### 2. Edit the Configuration

Edit the generated file `~/.config/granit/jobs.d/my-backup.yaml`:

```yaml
home-backup:
  sources:
    - /Users/me/Documents
    - /Users/me/Projects
  destination:
    type: local
    path: /Volumes/backup/home
  excludes:
    - node_modules/
    - .cache/
    - "*.tmp"
  retention:
    keep_hourly: 24    # Last 24 hours
    keep_daily: 7      # Last 7 days
    keep_weekly: 4     # Last 4 weeks
  rsync:
    delete: true
    compress: false
    hard_links: true
    acls: true
    xattrs: true
```

### 3. Validate and Run

```bash
# Validate configuration
granit validate

# Test with dry-run
granit run --dry-run my-backup

# Run the backup
granit run my-backup

# Or run all jobs
granit run

# List configured jobs
granit validate

# List configured jobs
granit list
```

## Configuration

### Global Defaults

Optional global defaults can be set in `~/.config/granit/global.yaml`:

```yaml
defaults:
  retention:
    keep_hourly: 24
    keep_daily: 7
    keep_weekly: 4
  rsync:
    delete: true
    compress: false
    hard_links: true
```

### Job Configuration

Each job is defined as a top-level key in a YAML file under `~/.config/granit/jobs.d/`:

```yaml
job-name:
  sources:           # List of absolute paths to back up
    - /path/to/dir1
    - /path/to/dir2
  
  destination:
    type: local      # "local" or "ssh"
    path: /backup/path
  
  excludes:          # rsync exclude patterns
    - node_modules/
    - .git/
  
  retention:
    keep_hourly: 24  # Keep last N hourly snapshots
    keep_daily: 7    # Keep latest per day for N days
    keep_weekly: 4   # Keep latest per week for N weeks
  
  rsync:
    delete: true          # Delete files not in source
    compress: false       # Compress during transfer
    hard_links: true      # Preserve hard links (-H)
    acls: true           # Preserve ACLs (-A)
    xattrs: true         # Preserve extended attributes (-X)
    numeric_ids: false   # Use numeric user/group IDs
    one_file_system: false  # Don't cross filesystem boundaries
```

### SSH Destinations

For remote backups over SSH:

```yaml
remote-backup:
  sources:
    - /Users/me/Documents
  destination:
    type: ssh
    user: backup
    host: nas.local
    path: /volume1/backups/laptop
    port: 22                    # Optional, defaults to 22
    identity_file: ~/.ssh/id_ed25519  # Optional
    ssh_args:                   # Optional extra SSH arguments
      - "-o"
      - "StrictHostKeyChecking=no"
  # ... rest of config
```

## Snapshot Structure

Backups are stored with the following structure at the destination:

```
/backup/path/
├── snapshots/
│   ├── 2026-02-17_080000/   # Full snapshot (space-efficient via hard links)
│   ├── 2026-02-17_090000/
│   ├── 2026-02-17_100000/
│   └── 2026-02-17_110000.incomplete/  # In-progress backup
├── current -> snapshots/2026-02-17_100000  # Symlink to latest complete snapshot
└── .lock                      # Lock file (prevents concurrent runs)
```

Each snapshot directory contains a complete view of your data at that point in time. Unchanged files are hard-linked to previous snapshots, so they don't consume additional disk space.

## Scheduling

### macOS (launchd)

Create `~/Library/LaunchAgents/com.user.granit.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.user.granit</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/granit</string>
        <string>run</string>
    </array>
    <key>StartInterval</key>
    <integer>3600</integer>
    <key>StandardOutPath</key>
    <string>/tmp/granit.log</string>
    <key>StandardErrorPath</key>
    <string>/tmp/granit.err</string>
</dict>
</plist>
```

Load it:

```bash
launchctl load ~/Library/LaunchAgents/com.user.granit.plist
```

### Linux (cron)

Add to your crontab:

```bash
# Run granit every hour
0 * * * * /usr/local/bin/granit run >> /var/log/granit.log 2>&1
```

### Linux (systemd)

Create `/etc/systemd/system/granit.service`:

```ini
[Unit]
Description=granit backup

[Service]
Type=oneshot
ExecStart=/usr/local/bin/granit run
```

Create `/etc/systemd/system/granit.timer`:

```ini
[Unit]
Description=Run granit hourly

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

Enable the timer:

```bash
sudo systemctl enable --now granit.timer
```

## Restoring Backups

### From Latest Snapshot

```bash
# The 'current' symlink always points to the latest successful snapshot
rsync -av /backup/path/current/ /restore/location/
```

### From Specific Timestamp

```bash
# List available snapshots
ls -1 /backup/path/snapshots/

# Restore from specific snapshot
rsync -av /backup/path/snapshots/2026-02-15_100000/ /restore/location/
```

### From Remote Snapshot

```bash
rsync -av user@host:/backup/path/current/ /restore/location/
```

## Development

```bash
# Run tests
go test ./...

# Run with race detector
go test -race ./...

# Build
go build -o granit ./cmd/granit

# Run locally
./granit validate
./granit run myjob
```

## Documentation

Comprehensive guides are available in the `docs/` directory:

- **[Configuration Guide](docs/configuration.md)** - Complete configuration reference with examples for local, SSH, and complex scenarios
- **[Usage Guide](docs/usage.md)** - Day-to-day usage, commands, flags, and workflows
- **[Restore Guide](docs/restore.md)** - How to restore files from backups (single files, directories, old versions)
- **[Scheduling Guide](docs/scheduling.md)** - Set up automated backups with cron, systemd timers, or macOS LaunchDaemon

## Status

**Current version: 1.0.0**

## License

MIT

## Philosophy

`granit` follows the principle of **boring reliability**:
- Use proven tools (rsync) rather than reinventing them
- Prefer atomic operations over complex state management
- Fail safely and loudly
- Keep dependencies minimal
- Be predictable and easy to debug

Hard-linked snapshots have been used successfully for decades (see rsnapshot, Time Machine, etc.). `granit` brings this proven pattern with modern configuration and Go's cross-platform reliability.

