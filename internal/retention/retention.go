// Package retention implements snapshot retention policies.
package retention

import (
	"fmt"
	"sort"
	"time"
)

// Policy defines how many snapshots to keep.
type Policy struct {
	KeepHourly int
	KeepDaily  int
	KeepWeekly int
}

// Snapshot represents a parsed snapshot with its timestamp.
type Snapshot struct {
	Name      string
	Timestamp time.Time
}

// CalculateKeepSet determines which snapshots to keep based on the policy.
// It never includes the currentSnapshot in the deletion set.
func CalculateKeepSet(snapshots []Snapshot, policy Policy, currentSnapshot string) []string {
	if len(snapshots) == 0 {
		return []string{}
	}

	// Sort by timestamp (newest first)
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].Timestamp.After(snapshots[j].Timestamp)
	})

	keepSet := make(map[string]bool)

	// Always keep current snapshot
	if currentSnapshot != "" {
		keepSet[currentSnapshot] = true
	}

	// Keep hourly snapshots
	if policy.KeepHourly > 0 {
		hourBuckets := make(map[string]string) // hour key -> snapshot name
		for _, snap := range snapshots {
			// Hour bucket: YYYY-MM-DD_HH
			hourKey := snap.Timestamp.Format("2006-01-02_15")
			if _, exists := hourBuckets[hourKey]; !exists {
				hourBuckets[hourKey] = snap.Name
			}
		}

		// Keep latest N hours
		hourKeys := make([]string, 0, len(hourBuckets))
		for k := range hourBuckets {
			hourKeys = append(hourKeys, k)
		}
		sort.Strings(hourKeys)

		// Reverse to get newest first
		for i, j := 0, len(hourKeys)-1; i < j; i, j = i+1, j-1 {
			hourKeys[i], hourKeys[j] = hourKeys[j], hourKeys[i]
		}

		for i := 0; i < len(hourKeys) && i < policy.KeepHourly; i++ {
			keepSet[hourBuckets[hourKeys[i]]] = true
		}
	}

	// Keep daily snapshots
	if policy.KeepDaily > 0 {
		dayBuckets := make(map[string]string) // day key -> snapshot name
		for _, snap := range snapshots {
			// Day bucket: YYYY-MM-DD
			dayKey := snap.Timestamp.Format("2006-01-02")
			if _, exists := dayBuckets[dayKey]; !exists {
				dayBuckets[dayKey] = snap.Name
			}
		}

		// Keep latest N days
		dayKeys := make([]string, 0, len(dayBuckets))
		for k := range dayBuckets {
			dayKeys = append(dayKeys, k)
		}
		sort.Strings(dayKeys)

		// Reverse to get newest first
		for i, j := 0, len(dayKeys)-1; i < j; i, j = i+1, j-1 {
			dayKeys[i], dayKeys[j] = dayKeys[j], dayKeys[i]
		}

		for i := 0; i < len(dayKeys) && i < policy.KeepDaily; i++ {
			keepSet[dayBuckets[dayKeys[i]]] = true
		}
	}

	// Keep weekly snapshots (ISO week)
	if policy.KeepWeekly > 0 {
		weekBuckets := make(map[string]string) // week key -> snapshot name
		for _, snap := range snapshots {
			// ISO Week bucket: YYYY-Www
			year, week := snap.Timestamp.ISOWeek()
			weekKey := fmt.Sprintf("%04d-W%02d", year, week)
			if _, exists := weekBuckets[weekKey]; !exists {
				weekBuckets[weekKey] = snap.Name
			}
		}

		// Keep latest N weeks
		weekKeys := make([]string, 0, len(weekBuckets))
		for k := range weekBuckets {
			weekKeys = append(weekKeys, k)
		}
		sort.Strings(weekKeys)

		// Reverse to get newest first
		for i, j := 0, len(weekKeys)-1; i < j; i, j = i+1, j-1 {
			weekKeys[i], weekKeys[j] = weekKeys[j], weekKeys[i]
		}

		for i := 0; i < len(weekKeys) && i < policy.KeepWeekly; i++ {
			keepSet[weekBuckets[weekKeys[i]]] = true
		}
	}

	// Convert set to list
	keepList := make([]string, 0, len(keepSet))
	for name := range keepSet {
		keepList = append(keepList, name)
	}

	return keepList
}

// ParseSnapshotName parses a snapshot directory name into a Snapshot.
// Expected format: YYYY-MM-DD_HHMMSS
func ParseSnapshotName(name string) (*Snapshot, error) {
	t, err := time.Parse("2006-01-02_150405", name)
	if err != nil {
		return nil, fmt.Errorf("invalid snapshot name format %q: %w", name, err)
	}

	return &Snapshot{
		Name:      name,
		Timestamp: t,
	}, nil
}
