// Package rsync provides utilities for building and executing rsync commands.
package rsync

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"

	"github.com/magnus/granit/internal/config"
)

// Command represents an rsync command to execute.
type Command struct {
	sources     []string
	destination string
	linkDest    string // previous snapshot for hard-linking
	excludes    []string
	options     config.RsyncOptions
	dryRun      bool
}

// NewCommand creates a new rsync command builder.
func NewCommand(sources []string, destination string, opts config.RsyncOptions) *Command {
	return &Command{
		sources:     sources,
		destination: destination,
		options:     opts,
	}
}

// WithLinkDest sets the previous snapshot path for hard-linking.
func (c *Command) WithLinkDest(path string) *Command {
	c.linkDest = path
	return c
}

// WithExcludes sets the exclude patterns.
func (c *Command) WithExcludes(patterns []string) *Command {
	c.excludes = patterns
	return c
}

// WithDryRun enables dry-run mode.
func (c *Command) WithDryRun(enabled bool) *Command {
	c.dryRun = enabled
	return c
}

// BuildArgs constructs the rsync argument list.
func (c *Command) BuildArgs() []string {
	args := []string{}

	// Archive mode (recursive, preserve permissions, times, symlinks, etc.)
	args = append(args, "-a")

	// Verbose output
	args = append(args, "-v")

	// Hard links
	if c.options.HardLinks {
		args = append(args, "-H")
	}

	// ACLs
	if c.options.ACLs {
		args = append(args, "-A")
	}

	// Extended attributes
	if c.options.Xattrs {
		args = append(args, "-X")
	}

	// Compression
	if c.options.Compress {
		args = append(args, "-z")
	}

	// Delete extraneous files from destination
	if c.options.Delete {
		args = append(args, "--delete")
	}

	// Numeric IDs
	if c.options.NumericIDs {
		args = append(args, "--numeric-ids")
	}

	// One file system
	if c.options.OneFileSystem {
		args = append(args, "--one-file-system")
	}

	// Link-dest for hard-linking to previous snapshot
	if c.linkDest != "" {
		args = append(args, "--link-dest="+c.linkDest)
	}

	// Exclude patterns
	for _, pattern := range c.excludes {
		args = append(args, "--exclude="+pattern)
	}

	// Extra arguments from config
	args = append(args, c.options.ExtraArgs...)

	// Dry run
	if c.dryRun {
		args = append(args, "--dry-run")
	}

	// Sources (can be multiple)
	args = append(args, c.sources...)

	// Destination
	args = append(args, c.destination)

	return args
}

// Execute runs the rsync command and returns the output.
func (c *Command) Execute() ([]byte, error) {
	args := c.BuildArgs()

	cmd := exec.Command("rsync", args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	// Combine stdout and stderr for complete output
	var output bytes.Buffer
	output.Write(stdout.Bytes())
	if stderr.Len() > 0 {
		output.WriteString("\n")
		output.Write(stderr.Bytes())
	}

	if err != nil {
		// Include rsync exit code in error
		return output.Bytes(), fmt.Errorf("rsync failed: %w\nOutput: %s", err, output.String())
	}

	return output.Bytes(), nil
}

// String returns a string representation of the command for logging.
func (c *Command) String() string {
	args := c.BuildArgs()
	return "rsync " + strings.Join(args, " ")
}
