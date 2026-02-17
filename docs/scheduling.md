# Scheduling Guide

This guide covers setting up automated backups using cron, systemd timers, and other scheduling methods.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Scheduling with Cron](#scheduling-with-cron)
- [Systemd Timers](#systemd-timers)
- [macOS LaunchDaemon](#macos-launchdaemon)
- [Windows Task Scheduler](#windows-task-scheduler)
- [Best Practices](#best-practices)
- [Monitoring](#monitoring)
- [Logging](#logging)

---

## Prerequisites

Before scheduling automated backups, you need a working backup configuration.

### Quick Setup

```bash
# 1. Create a backup job
granit init my-backup

# 2. Edit the configuration
vim ~/.config/granit/jobs.d/my-backup.yaml

# 3. Validate
granit validate

# 4. Test manually first
granit run --dry-run my-backup
granit run my-backup

# 5. Once working, set up scheduling (below)
```

**Important:** Always test your backup manually before scheduling it!

---

## Scheduling with Cron

Cron is the most common way to schedule backups on Linux and macOS.

### Basic Cron Setup

```bash
# Edit crontab
crontab -e

# Add backup schedule
0 * * * * /usr/local/bin/granit run -q >> /var/log/granit.log 2>&1
```

### Cron Time Format

```
┌───────────── minute (0-59)
│ ┌───────────── hour (0-23)
│ │ ┌───────────── day of month (1-31)
│ │ │ ┌───────────── month (1-12)
│ │ │ │ ┌───────────── day of week (0-6, Sunday=0)
│ │ │ │ │
* * * * * command
```

### Common Schedules

**Every hour:**
```bash
0 * * * * /usr/local/bin/granit run -q
```

**Every 2 hours:**
```bash
0 */2 * * * /usr/local/bin/granit run -q
```

**Every 4 hours:**
```bash
0 */4 * * * /usr/local/bin/granit run -q
```

**Twice daily (8 AM and 8 PM):**
```bash
0 8,20 * * * /usr/local/bin/granit run -q
```

**Daily at 2 AM:**
```bash
0 2 * * * /usr/local/bin/granit run -q
```

**Weekly on Sunday at 3 AM:**
```bash
0 3 * * 0 /usr/local/bin/granit run -q
```

**Weekdays only at 6 PM:**
```bash
0 18 * * 1-5 /usr/local/bin/granit run -q
```

**First day of month at midnight:**
```bash
0 0 1 * * /usr/local/bin/granit run -q
```

### Complete Cron Example

```bash
# Granit Automated Backups
# Run backups every hour
0 * * * * /usr/local/bin/granit run -q >> /var/log/granit/backup.log 2>&1

# Prune old snapshots daily at 2 AM
0 2 * * * /usr/local/bin/granit prune -q >> /var/log/granit/prune.log 2>&1

# Weekly backup verification on Sunday at 4 AM
0 4 * * 0 /usr/local/bin/verify-backups.sh >> /var/log/granit/verify.log 2>&1
```

### User vs System Cron

**User crontab** (runs as your user):
```bash
crontab -e
```

**System crontab** (runs as root, specify user):
```bash
sudo vim /etc/crontab
```
```
# System crontab format (includes user field)
0 * * * * root /usr/local/bin/granit run -q
```

### Set Environment Variables

Cron runs with minimal environment. Set variables explicitly:

```bash
# In crontab
PATH=/usr/local/bin:/usr/bin:/bin
GRANIT_CONFIG_DIR=/etc/granit
SHELL=/bin/bash

0 * * * * /usr/local/bin/granit run -q >> /var/log/granit.log 2>&1
```

---

## Systemd Timers

Modern Linux systems can use systemd timers instead of cron.

### Create Service File

**File:** `/etc/systemd/system/granit-backup.service`

```ini
[Unit]
Description=Granit Backup Service
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
User=backup
Group=backup
ExecStart=/usr/local/bin/granit run -q
StandardOutput=journal
StandardError=journal
Environment="GRANIT_CONFIG_DIR=/etc/granit"

[Install]
WantedBy=multi-user.target
```

### Create Timer File

**File:** `/etc/systemd/system/granit-backup.timer`

```ini
[Unit]
Description=Granit Backup Timer
Requires=granit-backup.service

[Timer]
# Run every hour
OnCalendar=hourly
# Run 5 minutes after boot if missed
OnBootSec=5min
# Allow up to 15 minutes of randomized delay
RandomizedDelaySec=15min
# Keep timer active
Persistent=true

[Install]
WantedBy=timers.target
```

### Timer Schedule Options

**Hourly:**
```ini
OnCalendar=hourly
```

**Daily at 2 AM:**
```ini
OnCalendar=*-*-* 02:00:00
```

**Every 4 hours:**
```ini
OnCalendar=0/4:00:00
```

**Twice daily:**
```ini
OnCalendar=*-*-* 08:00:00
OnCalendar=*-*-* 20:00:00
```

**Weekdays at 6 PM:**
```ini
OnCalendar=Mon-Fri 18:00:00
```

**Weekly on Sunday:**
```ini
OnCalendar=Sun *-*-* 03:00:00
```

### Enable and Start Timer

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable timer to start on boot
sudo systemctl enable granit-backup.timer

# Start timer now
sudo systemctl start granit-backup.timer

# Check timer status
sudo systemctl status granit-backup.timer

# List all timers
sudo systemctl list-timers

# View logs
sudo journalctl -u granit-backup.service -f
```

### Prune Timer

**File:** `/etc/systemd/system/granit-prune.service`

```ini
[Unit]
Description=Granit Prune Old Snapshots
After=network-online.target

[Service]
Type=oneshot
User=backup
Group=backup
ExecStart=/usr/local/bin/granit prune -q
StandardOutput=journal
StandardError=journal
Environment="GRANIT_CONFIG_DIR=/etc/granit"
```

**File:** `/etc/systemd/system/granit-prune.timer`

```ini
[Unit]
Description=Granit Prune Timer
Requires=granit-prune.service

[Timer]
# Run daily at 2 AM
OnCalendar=*-*-* 02:00:00
Persistent=true

[Install]
WantedBy=timers.target
```

Enable it:
```bash
sudo systemctl daemon-reload
sudo systemctl enable granit-prune.timer
sudo systemctl start granit-prune.timer
```

---

## macOS LaunchDaemon

macOS uses Launch Agents and Launch Daemons for scheduling.

### Create Launch Agent

**File:** `~/Library/LaunchAgents/com.granit.backup.plist`

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.granit.backup</string>
    
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/granit</string>
        <string>run</string>
        <string>-q</string>
    </array>
    
    <key>StartCalendarInterval</key>
    <dict>
        <key>Minute</key>
        <integer>0</integer>
    </dict>
    
    <key>StandardOutPath</key>
    <string>/tmp/granit.log</string>
    
    <key>StandardErrorPath</key>
    <string>/tmp/granit.error.log</string>
    
    <key>EnvironmentVariables</key>
    <dict>
        <key>PATH</key>
        <string>/usr/local/bin:/usr/bin:/bin</string>
    </dict>
</dict>
</plist>
```

### Schedule Options

**Every hour:**
```xml
<key>StartCalendarInterval</key>
<dict>
    <key>Minute</key>
    <integer>0</integer>
</dict>
```

**Daily at 2 AM:**
```xml
<key>StartCalendarInterval</key>
<dict>
    <key>Hour</key>
    <integer>2</integer>
    <key>Minute</key>
    <integer>0</integer>
</dict>
```

**Every 4 hours:**
```xml
<key>StartInterval</key>
<integer>14400</integer>  <!-- 4 hours in seconds -->
```

**Multiple times per day:**
```xml
<key>StartCalendarInterval</key>
<array>
    <dict>
        <key>Hour</key>
        <integer>8</integer>
        <key>Minute</key>
        <integer>0</integer>
    </dict>
    <dict>
        <key>Hour</key>
        <integer>20</integer>
        <key>Minute</key>
        <integer>0</integer>
    </dict>
</array>
```

### Load and Start

```bash
# Load the agent
launchctl load ~/Library/LaunchAgents/com.granit.backup.plist

# Start immediately
launchctl start com.granit.backup

# Check status
launchctl list | grep granit

# View logs
tail -f /tmp/granit.log

# Unload if needed
launchctl unload ~/Library/LaunchAgents/com.granit.backup.plist
```

---

## Windows Task Scheduler

For Windows users (with Granit in WSL or native).

### Using Task Scheduler GUI

1. Open Task Scheduler (`taskschd.msc`)
2. Create New Task
3. Configure:
   - **General tab:**
     - Name: "Granit Backup"
     - Run whether user is logged on or not
   - **Triggers tab:**
     - New trigger: Daily, every 1 hour
   - **Actions tab:**
     - Action: Start a program
     - Program: `C:\path\to\granit.exe run -q`
     - Or for WSL: `wsl.exe /usr/local/bin/granit run -q`
   - **Conditions tab:**
     - Uncheck "Start only if on AC power" (for laptops)
   - **Settings tab:**
     - Allow task to run on demand

### Using PowerShell

```powershell
# Create scheduled task
$action = New-ScheduledTaskAction -Execute 'C:\path\to\granit.exe' -Argument 'run -q'
$trigger = New-ScheduledTaskTrigger -Daily -At 2am
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -LogonType ServiceAccount -RunLevel Highest

Register-ScheduledTask -Action $action -Trigger $trigger -Settings $settings -Principal $principal -TaskName "Granit Backup"
```

### For WSL

```powershell
# Task for Granit in WSL
$action = New-ScheduledTaskAction -Execute 'wsl.exe' -Argument '/usr/local/bin/granit run -q'
$trigger = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Hours 1)

Register-ScheduledTask -Action $action -Trigger $trigger -TaskName "Granit WSL Backup"
```

---

## Best Practices

### 1. Use Appropriate Frequency

Match backup frequency to data change rate:

| Data Type | Suggested Frequency |
|-----------|-------------------|
| Active documents | Every 1-2 hours |
| Database snapshots | Every 4-6 hours |
| User home directories | Every 2-4 hours |
| Server configs | Daily |
| Media files (photos) | Daily or weekly |
| Archived data | Weekly or monthly |

### 2. Stagger Multiple Backups

Don't run all backups at once:

```bash
# Stagger backups to avoid resource contention
0 * * * * /usr/local/bin/granit run documents
15 * * * * /usr/local/bin/granit run photos
30 * * * * /usr/local/bin/granit run projects
```

### 3. Run During Off-Hours

Schedule resource-intensive backups during low-usage periods:

```bash
# Heavy backup during night
0 2 * * * /usr/local/bin/granit run large-dataset
```

### 4. Separate Prune from Backup

Run pruning less frequently than backups:

```bash
# Backup every hour
0 * * * * /usr/local/bin/granit run -q

# Prune once daily
0 2 * * * /usr/local/bin/granit prune -q
```

### 5. Add Randomized Delay

Prevent simultaneous backups across multiple machines:

```bash
# Sleep 0-15 minutes randomly before backup
* * * * * sleep $((RANDOM \% 900)) && /usr/local/bin/granit run -q
```

Or with systemd:
```ini
RandomizedDelaySec=15min
```

### 6. Check Prerequisites

Wrap backups in a script that checks conditions:

```bash
#!/bin/bash
# /usr/local/bin/granit-scheduled.sh

# Check if AC powered (laptop)
if command -v on_ac_power &> /dev/null; then
    if ! on_ac_power; then
        echo "On battery, skipping backup"
        exit 0
    fi
fi

# Check network (for SSH backups)
if ! ping -c 1 -W 2 nas.local &> /dev/null; then
    echo "Network unreachable, skipping backup"
    exit 0
fi

# Check disk space
USED=$(df /backup | tail -1 | awk '{print $5}' | sed 's/%//')
if [ "$USED" -gt 90 ]; then
    echo "Disk usage over 90%, skipping backup"
    /usr/local/bin/granit prune
    exit 0
fi

# Run backup
/usr/local/bin/granit run -q
```

Then schedule the wrapper:
```bash
0 * * * * /usr/local/bin/granit-scheduled.sh >> /var/log/granit-wrapper.log 2>&1
```

---

## Monitoring

### Email Notifications on Failure

```bash
#!/bin/bash
# /usr/local/bin/granit-with-notify.sh

if ! /usr/local/bin/granit run -q; then
    echo "Backup failed at $(date)" | mail -s "Granit Backup Failed" admin@example.com
    exit 1
fi
```

### Success Notifications

```bash
#!/bin/bash
# /usr/local/bin/granit-notify.sh

LOG_FILE="/var/log/granit-notify.log"

if /usr/local/bin/granit run -q; then
    echo "[$(date)] Backup succeeded" >> "$LOG_FILE"
    # Optional: send success notification to monitoring system
    curl -X POST https://monitor.example.com/backup/success
else
    echo "[$(date)] Backup FAILED" >> "$LOG_FILE"
    # Send failure alert
    curl -X POST https://monitor.example.com/backup/failure
    echo "Backup failed at $(date)" | mail -s "Granit Backup Failed" admin@example.com
    exit 1
fi
```

### Health Check Monitoring

```bash
#!/bin/bash
# /usr/local/bin/check-backup-health.sh

# Check if backups are recent (within 2 hours)
for job in $(granit list -q); do
    CURRENT=$(readlink /backup/$job/current 2>/dev/null)
    if [ -z "$CURRENT" ]; then
        echo "WARNING: No current snapshot for $job"
        continue
    fi
    
    SNAPSHOT_TIME=$(basename "$CURRENT" | cut -d_ -f1-2)
    SNAPSHOT_EPOCH=$(date -d "$SNAPSHOT_TIME" +%s 2>/dev/null)
    CURRENT_EPOCH=$(date +%s)
    AGE_HOURS=$(( (CURRENT_EPOCH - SNAPSHOT_EPOCH) / 3600 ))
    
    if [ $AGE_HOURS -gt 2 ]; then
        echo "WARNING: $job backup is $AGE_HOURS hours old!"
    else
        echo "OK: $job backup is current ($AGE_HOURS hours old)"
    fi
done
```

Schedule health check:
```bash
# Check backup health daily
0 9 * * * /usr/local/bin/check-backup-health.sh | mail -s "Backup Health Report" admin@example.com
```

---

## Logging

### Basic Logging

```bash
# Redirect to log file
0 * * * * /usr/local/bin/granit run -q >> /var/log/granit.log 2>&1
```

### Rotating Logs

Use logrotate to manage log files:

**File:** `/etc/logrotate.d/granit`

```
/var/log/granit/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0644 backup backup
}
```

### Structured Logging

```bash
#!/bin/bash
# /usr/local/bin/granit-logged.sh

LOG_DIR="/var/log/granit"
mkdir -p "$LOG_DIR"

DATE=$(date +%Y-%m-%d)
TIME=$(date +%H:%M:%S)
LOG_FILE="$LOG_DIR/backup-$DATE.log"

echo "[$DATE $TIME] Starting backup" >> "$LOG_FILE"

if /usr/local/bin/granit run -q 2>&1 | tee -a "$LOG_FILE"; then
    echo "[$DATE $TIME] Backup completed successfully" >> "$LOG_FILE"
    exit 0
else
    echo "[$DATE $TIME] Backup FAILED" >> "$LOG_FILE"
    exit 1
fi
```

### Syslog Integration

Send logs to syslog:

```bash
#!/bin/bash
# /usr/local/bin/granit-syslog.sh

logger -t granit "Starting backup"

if /usr/local/bin/granit run -q; then
    logger -t granit "Backup completed successfully"
    exit 0
else
    logger -p user.err -t granit "Backup FAILED"
    exit 1
fi
```

View logs:
```bash
journalctl -t granit -f
# or
grep granit /var/log/syslog
```

---

## Complete Production Example

Here's a complete, production-ready backup automation setup:

### 1. Main Backup Script

**File:** `/usr/local/bin/granit-production.sh`

```bash
#!/bin/bash
set -euo pipefail

# Configuration
LOG_DIR="/var/log/granit"
LOCK_FILE="/var/run/granit.lock"
ADMIN_EMAIL="admin@example.com"
MAX_DISK_USAGE=85

# Create log directory
mkdir -p "$LOG_DIR"

# Check if already running
if [ -f "$LOCK_FILE" ]; then
    echo "ERROR: Backup already running (lock file exists)"
    exit 1
fi
trap "rm -f $LOCK_FILE" EXIT
touch "$LOCK_FILE"

# Function to log messages
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" | tee -a "$LOG_DIR/backup.log"
}

# Function to send alert
alert() {
    echo "$*" | mail -s "Granit Alert" "$ADMIN_EMAIL"
}

# Check disk space
check_disk_space() {
    USED=$(df /backup | tail -1 | awk '{print $5}' | sed 's/%//')
    if [ "$USED" -gt "$MAX_DISK_USAGE" ]; then
        log "WARNING: Disk usage at ${USED}%, pruning old snapshots"
        /usr/local/bin/granit prune -q
    fi
}

# Check network (for remote backups)
check_network() {
    if ! ping -c 1 -W 2 8.8.8.8 &> /dev/null; then
        log "WARNING: Network unreachable, skipping remote backups"
        return 1
    fi
    return 0
}

# Main backup
main() {
    log "Starting backup cycle"
    
    check_disk_space
    
    if check_network; then
        NETWORK_OK=true
    else
        NETWORK_OK=false
    fi
    
    # Run backups
    if /usr/local/bin/granit run -q >> "$LOG_DIR/backup.log" 2>&1; then
        log "Backup completed successfully"
        
        # Update last success timestamp
        date +%s > /var/lib/granit/last-success
        
        return 0
    else
        log "ERROR: Backup failed"
        alert "Backup failed at $(date)"
        return 1
    fi
}

# Run main function
main
```

### 2. Crontab

```bash
# Granit Production Backups

# Set environment
PATH=/usr/local/bin:/usr/bin:/bin
SHELL=/bin/bash
MAILTO=admin@example.com

# Run backups every hour
0 * * * * /usr/local/bin/granit-production.sh

# Prune daily at 2 AM
0 2 * * * /usr/local/bin/granit prune -q >> /var/log/granit/prune.log 2>&1

# Health check daily at 9 AM
0 9 * * * /usr/local/bin/check-backup-health.sh | mail -s "Backup Health Report" admin@example.com

# Weekly verify on Sunday at 3 AM
0 3 * * 0 /usr/local/bin/verify-backups.sh >> /var/log/granit/verify.log 2>&1
```

### 3. Monitoring Script

**File:** `/usr/local/bin/check-backup-health.sh`

```bash
#!/bin/bash

ALERT_THRESHOLD_HOURS=2
STATUS_FILE="/var/lib/granit/last-success"

# Check last successful backup
if [ -f "$STATUS_FILE" ]; then
    LAST_SUCCESS=$(cat "$STATUS_FILE")
    CURRENT=$(date +%s)
    AGE_HOURS=$(( (CURRENT - LAST_SUCCESS) / 3600 ))
    
    if [ $AGE_HOURS -gt $ALERT_THRESHOLD_HOURS ]; then
        echo "CRITICAL: Last successful backup was $AGE_HOURS hours ago"
        exit 2
    else
        echo "OK: Last backup $AGE_HOURS hours ago"
    fi
else
    echo "WARNING: No backup success record found"
    exit 1
fi

# Check individual jobs
for job in $(granit list -q); do
    CURRENT=$(readlink /backup/$job/current 2>/dev/null)
    if [ -z "$CURRENT" ]; then
        echo "WARNING: No current snapshot for $job"
    else
        echo "OK: $job has current snapshot: $CURRENT"
    fi
done
```

---

## Next Steps

- **[Configuration Guide](configuration.md)** - Set up your backup jobs
- **[Usage Guide](usage.md)** - Learn backup commands
- **[Restore Guide](restore.md)** - Recover your files
- **[Troubleshooting](troubleshooting.md)** - Fix issues

---

## Quick Reference

**Hourly backups:**
```bash
0 * * * * /usr/local/bin/granit run -q >> /var/log/granit.log 2>&1
```

**Daily pruning:**
```bash
0 2 * * * /usr/local/bin/granit prune -q >> /var/log/granit-prune.log 2>&1
```

**Check cron:**
```bash
crontab -l
```

**View logs:**
```bash
tail -f /var/log/granit.log
```

**Test scheduled command:**
```bash
/usr/local/bin/granit run -q
```

