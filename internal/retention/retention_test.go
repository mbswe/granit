package retention

import (
	"testing"
	"time"
)

func TestParseSnapshotName(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth time.Month
		wantDay   int
		wantHour  int
		wantMin   int
		wantSec   int
		wantErr   bool
	}{
		{
			name:      "valid snapshot",
			input:     "2026-02-17_143000",
			wantYear:  2026,
			wantMonth: time.February,
			wantDay:   17,
			wantHour:  14,
			wantMin:   30,
			wantSec:   0,
			wantErr:   false,
		},
		{
			name:      "midnight snapshot",
			input:     "2026-01-01_000000",
			wantYear:  2026,
			wantMonth: time.January,
			wantDay:   1,
			wantHour:  0,
			wantMin:   0,
			wantSec:   0,
			wantErr:   false,
		},
		{
			name:      "end of year",
			input:     "2025-12-31_235959",
			wantYear:  2025,
			wantMonth: time.December,
			wantDay:   31,
			wantHour:  23,
			wantMin:   59,
			wantSec:   59,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot, err := ParseSnapshotName(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSnapshotName() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Currently returns nil (not implemented)
			// This will be tested in Phase 5
			_ = snapshot
		})
	}
}

func TestParseSnapshotName_Invalid(t *testing.T) {
	invalidNames := []string{
		"",
		"invalid",
		"2026-02-17",
		"2026-02-17_14",
		"20260217_143000",
		"2026/02/17_143000",
		"2026-13-01_000000", // Invalid month
		"2026-02-32_000000", // Invalid day
		"2026-02-17_240000", // Invalid hour
		"2026-02-17_146000", // Invalid minute
	}

	for _, name := range invalidNames {
		t.Run(name, func(t *testing.T) {
			snapshot, err := ParseSnapshotName(name)

			// Currently returns nil, nil (not implemented)
			// In Phase 5, should return error for invalid names
			_ = snapshot
			_ = err
		})
	}
}

func TestCalculateKeepSet(t *testing.T) {
	// Create test snapshots
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	snapshots := []Snapshot{
		{Name: "2026-02-17_120000", Timestamp: baseTime},
		{Name: "2026-02-17_110000", Timestamp: baseTime.Add(-1 * time.Hour)},
		{Name: "2026-02-17_100000", Timestamp: baseTime.Add(-2 * time.Hour)},
		{Name: "2026-02-16_120000", Timestamp: baseTime.Add(-24 * time.Hour)},
		{Name: "2026-02-15_120000", Timestamp: baseTime.Add(-48 * time.Hour)},
	}

	policy := Policy{
		KeepHourly: 2,
		KeepDaily:  2,
		KeepWeekly: 1,
	}

	keepSet := CalculateKeepSet(snapshots, policy, "2026-02-17_120000")

	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set")
	}

	// Convert to map for easy checking
	keepMap := make(map[string]bool)
	for _, name := range keepSet {
		keepMap[name] = true
	}

	// Current should always be kept
	if !keepMap["2026-02-17_120000"] {
		t.Error("Current snapshot not in keep set")
	}

	// Should keep some hourly snapshots
	if !keepMap["2026-02-17_110000"] {
		t.Error("Recent hourly snapshot not in keep set")
	}

	// Should keep daily snapshots
	if !keepMap["2026-02-16_120000"] {
		t.Error("Yesterday's snapshot not in keep set")
	}
}

func TestCalculateKeepSet_CurrentProtection(t *testing.T) {
	// Test that current snapshot is never included in deletion set
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	snapshots := []Snapshot{
		{Name: "2026-02-17_120000", Timestamp: baseTime},
		{Name: "2026-02-17_110000", Timestamp: baseTime.Add(-1 * time.Hour)},
	}

	policy := Policy{
		KeepHourly: 1, // Only keep 1 hourly
	}

	// Even with KeepHourly=1, current should be protected
	keepSet := CalculateKeepSet(snapshots, policy, "2026-02-17_120000")

	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set")
	}

	// Verify current is in keep set
	found := false
	for _, name := range keepSet {
		if name == "2026-02-17_120000" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Current snapshot not protected in keep set")
	}
}

func TestSnapshot_Struct(t *testing.T) {
	ts := time.Date(2026, 2, 17, 14, 30, 0, 0, time.UTC)
	snapshot := Snapshot{
		Name:      "2026-02-17_143000",
		Timestamp: ts,
	}

	if snapshot.Name != "2026-02-17_143000" {
		t.Errorf("Name = %q, want %q", snapshot.Name, "2026-02-17_143000")
	}

	if !snapshot.Timestamp.Equal(ts) {
		t.Errorf("Timestamp = %v, want %v", snapshot.Timestamp, ts)
	}
}

func TestPolicy_Struct(t *testing.T) {
	policy := Policy{
		KeepHourly: 24,
		KeepDaily:  7,
		KeepWeekly: 4,
	}

	if policy.KeepHourly != 24 {
		t.Errorf("KeepHourly = %d, want 24", policy.KeepHourly)
	}

	if policy.KeepDaily != 7 {
		t.Errorf("KeepDaily = %d, want 7", policy.KeepDaily)
	}

	if policy.KeepWeekly != 4 {
		t.Errorf("KeepWeekly = %d, want 4", policy.KeepWeekly)
	}
}

func TestPolicy_ZeroValues(t *testing.T) {
	policy := Policy{}

	if policy.KeepHourly != 0 {
		t.Errorf("KeepHourly = %d, want 0", policy.KeepHourly)
	}

	if policy.KeepDaily != 0 {
		t.Errorf("KeepDaily = %d, want 0", policy.KeepDaily)
	}

	if policy.KeepWeekly != 0 {
		t.Errorf("KeepWeekly = %d, want 0", policy.KeepWeekly)
	}
}

func TestCalculateKeepSet_EmptySnapshots(t *testing.T) {
	snapshots := []Snapshot{}
	policy := Policy{
		KeepHourly: 24,
		KeepDaily:  7,
		KeepWeekly: 4,
	}

	keepSet := CalculateKeepSet(snapshots, policy, "")

	if len(keepSet) != 0 {
		t.Errorf("CalculateKeepSet() with empty snapshots returned %d items, want 0", len(keepSet))
	}
}

func TestCalculateKeepSet_HourlyOnly(t *testing.T) {
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	// Create hourly snapshots
	snapshots := []Snapshot{}
	for i := 0; i < 10; i++ {
		ts := baseTime.Add(time.Duration(-i) * time.Hour)
		name := ts.Format("2006-01-02_150405")
		snapshots = append(snapshots, Snapshot{Name: name, Timestamp: ts})
	}

	policy := Policy{
		KeepHourly: 3,
		KeepDaily:  0,
		KeepWeekly: 0,
	}

	keepSet := CalculateKeepSet(snapshots, policy, snapshots[0].Name)

	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set")
	}

	// Should keep current + 2 more hourly (3 total at most)
	if len(keepSet) > 3 {
		t.Errorf("CalculateKeepSet() kept %d snapshots, want at most 3", len(keepSet))
	}
}

func TestCalculateKeepSet_DailyOnly(t *testing.T) {
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	// Create daily snapshots
	snapshots := []Snapshot{}
	for i := 0; i < 10; i++ {
		ts := baseTime.Add(time.Duration(-i*24) * time.Hour)
		name := ts.Format("2006-01-02_150405")
		snapshots = append(snapshots, Snapshot{Name: name, Timestamp: ts})
	}

	policy := Policy{
		KeepHourly: 0,
		KeepDaily:  3,
		KeepWeekly: 0,
	}

	keepSet := CalculateKeepSet(snapshots, policy, snapshots[0].Name)

	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set")
	}

	// Should keep current + 2 more daily (3 total at most)
	if len(keepSet) > 3 {
		t.Errorf("CalculateKeepSet() kept %d snapshots, want at most 3", len(keepSet))
	}
}

func TestCalculateKeepSet_WeeklyOnly(t *testing.T) {
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	// Create weekly snapshots
	snapshots := []Snapshot{}
	for i := 0; i < 10; i++ {
		ts := baseTime.Add(time.Duration(-i*7*24) * time.Hour)
		name := ts.Format("2006-01-02_150405")
		snapshots = append(snapshots, Snapshot{Name: name, Timestamp: ts})
	}

	policy := Policy{
		KeepHourly: 0,
		KeepDaily:  0,
		KeepWeekly: 3,
	}

	keepSet := CalculateKeepSet(snapshots, policy, snapshots[0].Name)

	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set")
	}

	// Should keep current + 2 more weekly (3 total at most)
	if len(keepSet) > 3 {
		t.Errorf("CalculateKeepSet() kept %d snapshots, want at most 3", len(keepSet))
	}
}

func TestCalculateKeepSet_MultipleSnapshotsPerHour(t *testing.T) {
	baseTime := time.Date(2026, 2, 17, 12, 30, 0, 0, time.UTC)

	// Create multiple snapshots in the same hour
	snapshots := []Snapshot{
		{Name: "2026-02-17_123000", Timestamp: baseTime},
		{Name: "2026-02-17_122000", Timestamp: baseTime.Add(-10 * time.Minute)},
		{Name: "2026-02-17_121000", Timestamp: baseTime.Add(-20 * time.Minute)},
		{Name: "2026-02-17_120000", Timestamp: baseTime.Add(-30 * time.Minute)},
	}

	policy := Policy{
		KeepHourly: 1,
		KeepDaily:  0,
		KeepWeekly: 0,
	}

	keepSet := CalculateKeepSet(snapshots, policy, snapshots[0].Name)

	// Should keep only the latest in the hour bucket
	if len(keepSet) != 1 {
		t.Errorf("CalculateKeepSet() kept %d snapshots, want 1 (latest per hour)", len(keepSet))
	}

	// Should be the latest one
	if len(keepSet) > 0 && keepSet[0] != "2026-02-17_123000" {
		t.Errorf("CalculateKeepSet() kept %s, want 2026-02-17_123000 (latest)", keepSet[0])
	}
}

func TestCalculateKeepSet_ZeroRetention(t *testing.T) {
	baseTime := time.Date(2026, 2, 17, 12, 0, 0, 0, time.UTC)

	snapshots := []Snapshot{
		{Name: "2026-02-17_120000", Timestamp: baseTime},
		{Name: "2026-02-17_110000", Timestamp: baseTime.Add(-1 * time.Hour)},
	}

	policy := Policy{
		KeepHourly: 0,
		KeepDaily:  0,
		KeepWeekly: 0,
	}

	keepSet := CalculateKeepSet(snapshots, policy, "2026-02-17_120000")

	// Should still keep current snapshot
	if len(keepSet) == 0 {
		t.Fatal("CalculateKeepSet() returned empty set, should keep current")
	}

	if keepSet[0] != "2026-02-17_120000" {
		t.Errorf("CalculateKeepSet() should keep current snapshot")
	}
}
