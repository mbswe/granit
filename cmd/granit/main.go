package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/magnus/granit/internal/config"
	"github.com/magnus/granit/internal/runner"
)

const version = "1.0.0"

// Global flags
var (
	flagDryRun  bool
	flagVerbose bool
	flagQuiet   bool
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	command := os.Args[1]

	// Handle version and help early
	switch command {
	case "version", "-v", "--version":
		fmt.Printf("granit version %s\n", version)
		return
	case "help", "-h", "--help":
		printUsage()
		return
	}

	// Parse global flags for other commands
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	fs.BoolVar(&flagDryRun, "dry-run", false, "Show what would be done without making changes")
	fs.BoolVar(&flagDryRun, "n", false, "Show what would be done (shorthand)")
	fs.BoolVar(&flagVerbose, "verbose", false, "Enable verbose output")
	fs.BoolVar(&flagVerbose, "v", false, "Enable verbose output (shorthand)")
	fs.BoolVar(&flagQuiet, "quiet", false, "Suppress non-error output")
	fs.BoolVar(&flagQuiet, "q", false, "Suppress non-error output (shorthand)")

	fs.Parse(os.Args[2:])

	switch command {
	case "init":
		cmdInit(fs.Args())
	case "run":
		cmdRun(fs.Args())
	case "list":
		cmdList()
	case "prune":
		cmdPrune(fs.Args())
	case "validate":
		cmdValidate()
	default:
		_, _ = fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`granit - incremental rsync snapshot backups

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

Flags:
  -n, --dry-run     Show what would be done without making changes
  -v, --verbose     Enable verbose output (show rsync details)
  -q, --quiet       Suppress non-error output

Examples:
  granit init my-backup         # Create a new job configuration
  granit run                    # Run all jobs
  granit run my-backup          # Run a specific job
  granit run --dry-run          # Preview what would happen
  granit run -v my-backup       # Run with verbose output
  granit list                   # Show all configured jobs
  granit prune                  # Prune all jobs
  granit prune my-backup        # Prune specific job
  granit validate               # Check config and dependencies

Configuration:
  Global defaults: ~/.config/granit/global.yaml
  Job configs:     ~/.config/granit/jobs.d/*.yaml

  Set GRANIT_CONFIG_DIR to use a different config directory.

Version: %s
`, version)
}

func cmdInit(args []string) {
	// Determine job name
	var jobName string
	if len(args) > 0 {
		jobName = args[0]
	} else {
		jobName = "my-backup"
	}

	// Get config directory
	configDir := config.GetConfigDir()
	jobsDir := filepath.Join(configDir, "jobs.d")

	// Create jobs directory if it doesn't exist
	if err := os.MkdirAll(jobsDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating config directory: %v\n", err)
		os.Exit(1)
	}

	// Check if job already exists
	jobFile := filepath.Join(jobsDir, jobName+".yaml")
	if _, err := os.Stat(jobFile); err == nil {
		fmt.Fprintf(os.Stderr, "Error: job configuration already exists: %s\n", jobFile)
		os.Exit(1)
	}

	// Create template configuration
	homeDir, _ := os.UserHomeDir()
	template := fmt.Sprintf(`%s:
  sources:
    - %s/Documents
    # - %s/other-path
  
  destination:
    type: local
    path: /backup/%s
    
    # For SSH destination, use:
    # type: ssh
    # user: backup
    # host: nas.example.com
    # path: /volume1/backups/%s
    # identity_file: ~/.ssh/backup_key
  
  retention:
    keep_hourly: 24    # Keep 24 hourly snapshots
    keep_daily: 7      # Keep 7 daily snapshots
    keep_weekly: 4     # Keep 4 weekly snapshots
  
  excludes:
    - "*.tmp"
    - ".cache/"
    - "node_modules/"
    # - ".git/"
  
  rsync:
    delete: true       # Delete files removed from source
    hard_links: true   # Preserve hard links
    # compress: true   # Enable for SSH destinations
`, jobName, homeDir, homeDir, jobName, jobName)

	// Write configuration file
	if err := os.WriteFile(jobFile, []byte(template), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing config file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Created job configuration: %s\n\n", jobFile)
	fmt.Println("Next steps:")
	fmt.Printf("  1. Edit the configuration: %s\n", jobFile)
	fmt.Println("  2. Validate: granit validate")
	fmt.Printf("  3. Test run: granit run --dry-run %s\n", jobName)
	fmt.Printf("  4. Run backup: granit run %s\n", jobName)
}

func cmdRun(args []string) {
	// Determine job name from args
	var jobName string
	if len(args) > 0 {
		jobName = args[0]
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(2)
	}

	// Create runner with options
	r := runner.New(cfg)
	r.DryRun = flagDryRun
	r.Verbose = flagVerbose
	r.Quiet = flagQuiet

	// Show dry-run notice
	if flagDryRun {
		fmt.Println("🔍 DRY RUN MODE - No changes will be made")
		fmt.Println()
	}

	// Run specific job or all jobs
	if jobName != "" {
		if !flagQuiet {
			fmt.Printf("Running job: %s\n\n", jobName)
		}
		if err := r.RunJob(jobName); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := r.RunAll(); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func cmdList() {
	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(2)
	}

	if len(cfg.Jobs) == 0 {
		fmt.Println("No jobs configured.")
		fmt.Println("\nCreate a job configuration in ~/.config/granit/jobs.d/")
		return
	}

	if flagQuiet {
		// Just list job names
		for name := range cfg.Jobs {
			fmt.Println(name)
		}
		return
	}

	fmt.Printf("Configured Jobs (%d):\n", len(cfg.Jobs))
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	for name, job := range cfg.Jobs {
		fmt.Printf("📦 %s\n", name)
		fmt.Println(strings.Repeat("-", 70))

		// Sources
		fmt.Printf("  Sources: %d path(s)\n", len(job.Sources))
		if flagVerbose {
			for _, src := range job.Sources {
				fmt.Printf("    • %s\n", src)
			}
		}

		// Destination
		fmt.Print("  Destination: ")
		if job.Destination.Type == "ssh" {
			fmt.Printf("%s@%s:%s (SSH)\n",
				job.Destination.User,
				job.Destination.Host,
				job.Destination.Path)
			if flagVerbose && job.Destination.Port > 0 {
				fmt.Printf("    Port: %d\n", job.Destination.Port)
			}
			if flagVerbose && job.Destination.IdentityFile != "" {
				fmt.Printf("    Identity: %s\n", job.Destination.IdentityFile)
			}
		} else {
			fmt.Printf("%s (local)\n", job.Destination.Path)
		}

		// Retention
		fmt.Printf("  Retention: %dh / %dd / %dw\n",
			job.Retention.KeepHourly,
			job.Retention.KeepDaily,
			job.Retention.KeepWeekly)

		// Excludes
		if len(job.Excludes) > 0 {
			fmt.Printf("  Excludes: %d pattern(s)", len(job.Excludes))
			if flagVerbose {
				fmt.Println()
				for _, pattern := range job.Excludes {
					fmt.Printf("    • %s\n", pattern)
				}
			} else {
				fmt.Println()
			}
		}

		// Rsync options
		if flagVerbose {
			opts := []string{}
			if job.RsyncOpts.Delete {
				opts = append(opts, "delete")
			}
			if job.RsyncOpts.HardLinks {
				opts = append(opts, "hard-links")
			}
			if job.RsyncOpts.ACLs {
				opts = append(opts, "acls")
			}
			if job.RsyncOpts.Xattrs {
				opts = append(opts, "xattrs")
			}
			if job.RsyncOpts.Compress {
				opts = append(opts, "compress")
			}
			if len(opts) > 0 {
				fmt.Printf("  Rsync: %s\n", strings.Join(opts, ", "))
			}
		}

		fmt.Println()
	}

	if !flagVerbose {
		fmt.Println("Use -v/--verbose for more details")
	}
}

func cmdPrune(args []string) {
	// Determine job name from args
	var jobName string
	if len(args) > 0 {
		jobName = args[0]
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(2)
	}

	// Create runner
	r := runner.New(cfg)

	// Prune specific job or all jobs
	if jobName != "" {
		fmt.Printf("Pruning job: %s\n\n", jobName)
		if err := r.PruneJob(jobName); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := r.PruneAll(); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func cmdValidate() {
	fmt.Println("Validating configuration...")
	fmt.Println()

	// Check dependencies first
	fmt.Print("Checking dependencies... ")
	if err := config.CheckDependencies(); err != nil {
		fmt.Printf("❌\n  Error: %v\n", err)
		os.Exit(2)
	}
	fmt.Println("✓")

	// Load configuration
	fmt.Print("Loading configuration... ")
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("❌\n  Error: %v\n", err)
		os.Exit(2)
	}
	fmt.Println("✓")

	// Validate configuration
	fmt.Print("Validating jobs... ")
	if err := cfg.Validate(); err != nil {
		fmt.Printf("❌\n  Error: %v\n", err)
		os.Exit(2)
	}
	fmt.Println("✓")

	// Show summary
	fmt.Println()
	fmt.Printf("Configuration is valid!\n")
	fmt.Printf("Found %d job(s):\n", len(cfg.Jobs))
	for name, job := range cfg.Jobs {
		fmt.Printf("  • %s\n", name)
		fmt.Printf("    Sources: %d path(s)\n", len(job.Sources))
		fmt.Printf("    Destination: %s (%s)\n", job.Destination.Path, job.Destination.Type)
		if job.Destination.Type == "ssh" {
			fmt.Printf("    Remote: %s@%s\n", job.Destination.User, job.Destination.Host)
		}
		fmt.Printf("    Retention: %dh/%dd/%dw\n",
			job.Retention.KeepHourly,
			job.Retention.KeepDaily,
			job.Retention.KeepWeekly)
	}
}
