package rsync

import (
	"testing"

	"github.com/magnus/granit/internal/config"
)

func TestNewCommand(t *testing.T) {
	sources := []string{"/home/user/data", "/home/user/docs"}
	destination := "/backup/path"
	opts := config.RsyncOptions{
		Delete:     true,
		Compress:   false,
		HardLinks:  true,
		ACLs:       true,
		Xattrs:     true,
		NumericIDs: false,
	}

	cmd := NewCommand(sources, destination, opts)

	if cmd == nil {
		t.Fatal("NewCommand() returned nil")
	}

	if len(cmd.sources) != 2 {
		t.Errorf("sources length = %d, want 2", len(cmd.sources))
	}

	if cmd.destination != destination {
		t.Errorf("destination = %q, want %q", cmd.destination, destination)
	}

	if cmd.options.Delete != true {
		t.Error("options.Delete should be true")
	}

	if cmd.options.HardLinks != true {
		t.Error("options.HardLinks should be true")
	}
}

func TestCommand_WithLinkDest(t *testing.T) {
	cmd := NewCommand([]string{"/data"}, "/backup", config.RsyncOptions{})

	linkDest := "/backup/snapshots/2026-02-17_100000"
	result := cmd.WithLinkDest(linkDest)

	// Should return the same command for chaining
	if result != cmd {
		t.Error("WithLinkDest() should return the same command for chaining")
	}

	if cmd.linkDest != linkDest {
		t.Errorf("linkDest = %q, want %q", cmd.linkDest, linkDest)
	}
}

func TestCommand_WithExcludes(t *testing.T) {
	cmd := NewCommand([]string{"/data"}, "/backup", config.RsyncOptions{})

	excludes := []string{"*.tmp", ".cache/", "node_modules/"}
	result := cmd.WithExcludes(excludes)

	if result != cmd {
		t.Error("WithExcludes() should return the same command for chaining")
	}

	if len(cmd.excludes) != 3 {
		t.Errorf("excludes length = %d, want 3", len(cmd.excludes))
	}

	for i, expected := range excludes {
		if cmd.excludes[i] != expected {
			t.Errorf("excludes[%d] = %q, want %q", i, cmd.excludes[i], expected)
		}
	}
}

func TestCommand_WithDryRun(t *testing.T) {
	cmd := NewCommand([]string{"/data"}, "/backup", config.RsyncOptions{})

	result := cmd.WithDryRun(true)

	if result != cmd {
		t.Error("WithDryRun() should return the same command for chaining")
	}

	if !cmd.dryRun {
		t.Error("dryRun should be true")
	}

	// Test setting to false
	cmd.WithDryRun(false)
	if cmd.dryRun {
		t.Error("dryRun should be false")
	}
}

func TestCommand_Chaining(t *testing.T) {
	// Test that methods can be chained
	cmd := NewCommand([]string{"/data"}, "/backup", config.RsyncOptions{}).
		WithLinkDest("/prev").
		WithExcludes([]string{"*.tmp"}).
		WithDryRun(true)

	if cmd.linkDest != "/prev" {
		t.Error("linkDest not set correctly in chain")
	}

	if len(cmd.excludes) != 1 {
		t.Error("excludes not set correctly in chain")
	}

	if !cmd.dryRun {
		t.Error("dryRun not set correctly in chain")
	}
}

func TestCommand_BuildArgs(t *testing.T) {
	opts := config.RsyncOptions{
		Delete:    true,
		Compress:  true,
		HardLinks: true,
		ACLs:      true,
		Xattrs:    true,
	}

	cmd := NewCommand(
		[]string{"/source1", "/source2"},
		"/destination",
		opts,
	).WithExcludes([]string{"*.tmp", ".cache/"}).
		WithLinkDest("/prev-snapshot")

	args := cmd.BuildArgs()

	if args == nil {
		t.Fatal("BuildArgs() returned nil")
	}

	// Verify essential arguments are present

	essentialArgs := []string{"-a", "-v", "-H", "-A", "-X", "-z", "--delete"}
	for _, arg := range essentialArgs {
		if !contains(args, arg) {
			t.Errorf("BuildArgs() missing required argument: %s", arg)
		}
	}

	// Verify link-dest
	if !containsPrefix(args, "--link-dest=") {
		t.Error("BuildArgs() missing --link-dest")
	}

	// Verify excludes
	if !contains(args, "--exclude=*.tmp") {
		t.Error("BuildArgs() missing exclude pattern")
	}

	// Verify sources and destination are last
	if len(args) < 3 {
		t.Fatalf("BuildArgs() too short: %v", args)
	}

	lastThree := args[len(args)-3:]
	if lastThree[0] != "/source1" || lastThree[1] != "/source2" || lastThree[2] != "/destination" {
		t.Errorf("BuildArgs() sources/dest not at end: %v", lastThree)
	}
}

// Helper functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsPrefix(slice []string, prefix string) bool {
	for _, s := range slice {
		if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

func TestCommand_Execute(t *testing.T) {
	cmd := NewCommand([]string{"/data"}, "/backup", config.RsyncOptions{})

	// Execute test skipped - requires rsync installed and test data
	// This would be tested in integration tests
	_ = cmd
	t.Skip("Execute test requires rsync binary and test data")
}

func TestCommand_MultipleSources(t *testing.T) {
	sources := []string{
		"/home/user/Documents",
		"/home/user/Pictures",
		"/home/user/Videos",
	}

	cmd := NewCommand(sources, "/backup", config.RsyncOptions{})

	if len(cmd.sources) != 3 {
		t.Errorf("sources length = %d, want 3", len(cmd.sources))
	}

	for i, expected := range sources {
		if cmd.sources[i] != expected {
			t.Errorf("sources[%d] = %q, want %q", i, cmd.sources[i], expected)
		}
	}
}

func TestCommand_OptionsVariations(t *testing.T) {
	tests := []struct {
		name string
		opts config.RsyncOptions
	}{
		{
			name: "all options enabled",
			opts: config.RsyncOptions{
				Delete:        true,
				Compress:      true,
				HardLinks:     true,
				ACLs:          true,
				Xattrs:        true,
				NumericIDs:    true,
				OneFileSystem: true,
			},
		},
		{
			name: "minimal options",
			opts: config.RsyncOptions{
				Delete: true,
			},
		},
		{
			name: "compression only",
			opts: config.RsyncOptions{
				Compress: true,
			},
		},
		{
			name: "with extra args",
			opts: config.RsyncOptions{
				ExtraArgs: []string{"--verbose", "--progress"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := NewCommand([]string{"/data"}, "/backup", tt.opts)

			if cmd.options.Delete != tt.opts.Delete {
				t.Errorf("Delete = %v, want %v", cmd.options.Delete, tt.opts.Delete)
			}

			if cmd.options.Compress != tt.opts.Compress {
				t.Errorf("Compress = %v, want %v", cmd.options.Compress, tt.opts.Compress)
			}

			if len(cmd.options.ExtraArgs) != len(tt.opts.ExtraArgs) {
				t.Errorf("ExtraArgs length = %d, want %d", len(cmd.options.ExtraArgs), len(tt.opts.ExtraArgs))
			}
		})
	}
}
