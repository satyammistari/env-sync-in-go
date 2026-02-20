package reporter

import (
	"fmt"
	"io"

	"github.com/fatih/color"
	"github.com/satyammistari/env-sync/internal/differ"
	"github.com/satyammistari/env-sync/internal/parser"
)

// Config holds reporter configuration
type Config struct {
	NoColor bool
	CIMode  bool
	Verbose bool
}

// Reporter handles output formatting for env-sync
type Reporter struct {
	config Config
	writer io.Writer
}

// New creates a new Reporter instance
func New(config Config, writer io.Writer) *Reporter {
	// Disable color globally if NoColor is set
	if config.NoColor {
		color.NoColor = true
	}

	return &Reporter{
		config: config,
		writer: writer,
	}
}

// PrintCheckResult prints the results of a check command
func (r *Reporter) PrintCheckResult(result differ.DiffResult, sourcePath, targetPath string) {
	if r.config.CIMode {
		r.printCheckResultCI(result, sourcePath, targetPath)
		return
	}

	// Header
	fmt.Fprintf(r.writer, "Comparing %s → %s\n\n", sourcePath, targetPath)

	// Missing in target
	if len(result.MissingInTarget) > 0 {
		redBold := color.New(color.FgRed, color.Bold)
		redBold.Fprintf(r.writer, "MISSING IN %s (%d keys):\n", targetPath, len(result.MissingInTarget))
		for _, key := range result.MissingInTarget {
			red := color.New(color.FgRed)
			red.Fprintf(r.writer, "  ✗ %s\n", key)
		}
		fmt.Fprintln(r.writer)
	}

	// Missing in source
	if len(result.MissingInSource) > 0 {
		yellow := color.New(color.FgYellow)
		yellow.Fprintf(r.writer, "MISSING IN %s (%d keys):\n", sourcePath, len(result.MissingInSource))
		for _, key := range result.MissingInSource {
			yellow.Fprintf(r.writer, "  ✗ %s\n", key)
		}
		fmt.Fprintln(r.writer)
	}

	// Empty values in source
	if len(result.EmptyInSource) > 0 {
		yellow := color.New(color.FgYellow)
		yellow.Fprintf(r.writer, "EMPTY VALUES in %s (%d keys):\n", sourcePath, len(result.EmptyInSource))
		for _, key := range result.EmptyInSource {
			yellow.Fprintf(r.writer, "  ⚠ %s\n", key)
		}
		fmt.Fprintln(r.writer)
	}

	// Matched
	if len(result.Matched) > 0 {
		green := color.New(color.FgGreen)
		green.Fprintf(r.writer, "Matched: %d keys ✓\n", len(result.Matched))
		fmt.Fprintln(r.writer)
	}

	// Footer
	if result.HasDrift {
		fmt.Fprintf(r.writer, "Run `env-sync fix` to auto-update %s\n", targetPath)
	} else {
		green := color.New(color.FgGreen)
		green.Fprintln(r.writer, "✓ No drift detected. All keys are in sync.")
	}
}

// printCheckResultCI prints results in CI mode (no colors, minimal output)
func (r *Reporter) printCheckResultCI(result differ.DiffResult, sourcePath, targetPath string) {
	hasIssues := false

	if len(result.MissingInTarget) > 0 {
		hasIssues = true
		for _, key := range result.MissingInTarget {
			fmt.Fprintf(r.writer, "MISSING_IN_TARGET: %s\n", key)
		}
	}

	if len(result.MissingInSource) > 0 {
		hasIssues = true
		for _, key := range result.MissingInSource {
			fmt.Fprintf(r.writer, "MISSING_IN_SOURCE: %s\n", key)
		}
	}

	if len(result.EmptyInTarget) > 0 {
		hasIssues = true
		for _, key := range result.EmptyInTarget {
			fmt.Fprintf(r.writer, "EMPTY_IN_TARGET: %s\n", key)
		}
	}

	if !hasIssues {
		fmt.Fprintln(r.writer, "No drift detected")
	}
}

// PrintFixPreview prints a preview of keys that would be added
func (r *Reporter) PrintFixPreview(keys []string, targetPath string) {
	green := color.New(color.FgGreen)
	for _, key := range keys {
		green.Fprintf(r.writer, "+ %s=<placeholder>\n", key)
	}
}

// PrintDiffResult prints a git-style diff between two files
func (r *Reporter) PrintDiffResult(result differ.DiffResult, source, target parser.EnvFile) {
	// Collect all keys
	allKeys := make(map[string]bool)
	for key := range source.Entries {
		allKeys[key] = true
	}
	for key := range target.Entries {
		allKeys[key] = true
	}

	// Sort keys
	keys := make([]string, 0, len(allKeys))
	for key := range allKeys {
		keys = append(keys, key)
	}
	// Simple sort
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	green := color.New(color.FgGreen)
	red := color.New(color.FgRed)
	dim := color.New(color.Faint)

	for _, key := range keys {
		sourceEntry, inSource := source.Entries[key]
		targetEntry, inTarget := target.Entries[key]

		if inSource && !inTarget {
			// Only in source - show with green +
			green.Fprintf(r.writer, "+ %s=%s\n", key, sourceEntry.Value)
		} else if !inSource && inTarget {
			// Only in target - show with red -
			red.Fprintf(r.writer, "- %s=%s\n", key, targetEntry.Value)
		} else if inSource && inTarget {
			// In both - show dimmed
			dim.Fprintf(r.writer, "  %s=%s\n", key, sourceEntry.Value)
		}
	}
}
