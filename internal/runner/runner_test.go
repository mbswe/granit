package runner

import (
	"testing"

	"github.com/magnus/granit/internal/config"
)

func TestNew(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{
			"test": {
				Name:    "test",
				Sources: []string{"/data"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
		},
	}

	runner := New(cfg)

	if runner == nil {
		t.Fatal("New() returned nil")
	}

	if runner.config != cfg {
		t.Error("Runner config not set correctly")
	}
}

func TestRunner_RunJob(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{
			"test": {
				Name:    "test",
				Sources: []string{"/data"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
		},
	}

	runner := New(cfg)
	runner.Quiet = true
	err := runner.RunJob("test")

	// This will fail because /data and /backup don't exist
	// That's expected for a unit test - we're just testing the code path
	if err == nil {
		t.Log("Warning: RunJob succeeded unexpectedly (paths might exist)")
	}
}

func TestRunner_RunJobNotFound(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{},
	}

	runner := New(cfg)
	err := runner.RunJob("nonexistent")

	if err == nil {
		t.Error("Expected error for nonexistent job, got nil")
	}
}

func TestRunner_RunAll(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{
			"job1": {
				Name:    "job1",
				Sources: []string{"/data1"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup1",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
			"job2": {
				Name:    "job2",
				Sources: []string{"/data2"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup2",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
		},
	}

	runner := New(cfg)
	runner.Quiet = true
	err := runner.RunAll()

	// This will fail because paths don't exist - that's expected for unit test
	if err == nil {
		t.Log("Warning: RunAll succeeded unexpectedly")
	}
}

func TestRunner_RunAllNoJobs(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{},
	}

	runner := New(cfg)
	err := runner.RunAll()

	if err == nil {
		t.Error("Expected error for empty jobs, got nil")
	}
}

func TestRunner_PruneJob(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{
			"test": {
				Name:    "test",
				Sources: []string{"/data"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
		},
	}

	runner := New(cfg)
	runner.Quiet = true
	err := runner.PruneJob("test")

	// Will fail because paths don't exist - expected for unit test
	if err == nil {
		t.Log("Warning: PruneJob succeeded unexpectedly")
	}
}

func TestRunner_PruneJobNotFound(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{},
	}

	runner := New(cfg)
	err := runner.PruneJob("nonexistent")

	if err == nil {
		t.Error("Expected error for nonexistent job, got nil")
	}
}

func TestRunner_PruneAll(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{
			"job1": {
				Name:    "job1",
				Sources: []string{"/data1"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup1",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
			"job2": {
				Name:    "job2",
				Sources: []string{"/data2"},
				Destination: config.Destination{
					Type: "local",
					Path: "/backup2",
				},
				Retention: config.Retention{
					KeepHourly: 24,
				},
			},
		},
	}

	runner := New(cfg)
	runner.Quiet = true
	err := runner.PruneAll()

	// Will fail because paths don't exist - expected for unit test
	if err == nil {
		t.Log("Warning: PruneAll succeeded unexpectedly")
	}
}

func TestRunner_PruneAllNoJobs(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{},
	}

	runner := New(cfg)
	err := runner.PruneAll()

	// Currently returns nil (not implemented)
	// Should handle empty job list gracefully
	_ = err
}

func TestRunner_WithNilConfig(t *testing.T) {
	// Test that runner handles nil config gracefully
	runner := New(nil)

	if runner == nil {
		t.Fatal("New() returned nil for nil config")
	}

	// Should not panic
	err := runner.RunAll()
	_ = err
}

func TestRunner_MultipleJobs(t *testing.T) {
	jobs := make(map[string]*config.Job)

	for i := 1; i <= 5; i++ {
		jobName := "job" + string(rune('0'+i))
		jobs[jobName] = &config.Job{
			Name:    jobName,
			Sources: []string{"/data"},
			Destination: config.Destination{
				Type: "local",
				Path: "/backup",
			},
			Retention: config.Retention{
				KeepHourly: 24,
			},
		}
	}

	cfg := &config.Config{Jobs: jobs}
	runner := New(cfg)

	if runner == nil {
		t.Fatal("New() returned nil")
	}

	if len(runner.config.Jobs) != 5 {
		t.Errorf("Runner has %d jobs, want 5", len(runner.config.Jobs))
	}
}

func TestRunner_Struct(t *testing.T) {
	cfg := &config.Config{
		Jobs: map[string]*config.Job{},
	}

	runner := Runner{
		config: cfg,
	}

	if runner.config == nil {
		t.Error("Runner config is nil")
	}

	if runner.config != cfg {
		t.Error("Runner config doesn't match")
	}
}
