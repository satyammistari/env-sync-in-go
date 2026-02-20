package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/satyammistari/env-sync/internal/differ"
	"github.com/satyammistari/env-sync/internal/parser"
	"github.com/satyammistari/env-sync/internal/reporter"
)

var (
	ciMode   bool
	strict   bool
	ignore   string
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Check for drift between .env and .env.example",
	RunE:  runCheck,
}

func init() {
	checkCmd.Flags().BoolVar(&ciMode, "ci", false, "CI mode: no color, exit 1 on any drift, minimal output")
	checkCmd.Flags().BoolVar(&strict, "strict", false, "Treat empty values in .env as errors too")
	checkCmd.Flags().StringVar(&ignore, "ignore", "", "Comma-separated list of keys to ignore")
	rootCmd.AddCommand(checkCmd)
}

func runCheck(cmd *cobra.Command, args []string) error {
	// Parse both files
	sourceFile, err := parser.ParseFile(sourcePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing source file %s: %v\n", sourcePath, err)
		os.Exit(2)
		return err
	}

	targetFile, err := parser.ParseFile(targetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing target file %s: %v\n", targetPath, err)
		os.Exit(2)
	}

	// Get ignore list
	ignoreKeys := make(map[string]bool)
	if ignore != "" {
		for _, key := range strings.Split(ignore, ",") {
			ignoreKeys[strings.TrimSpace(key)] = true
		}
	}

	// Filter ignored keys from source and target
	filteredSource := filterIgnoredKeys(sourceFile, ignoreKeys)
	filteredTarget := filterIgnoredKeys(targetFile, ignoreKeys)

	// Run differ
	diffResult := differ.Diff(filteredSource, filteredTarget)

	// Apply strict mode if enabled
	if strict {
		diffResult.HasDrift = diffResult.HasDrift || len(diffResult.EmptyInSource) > 0
	}

	// Create reporter config
	config := reporter.Config{
		NoColor: noColor || ciMode,
		CIMode:  ciMode,
		Verbose: !ciMode,
	}

	// Print results
	rep := reporter.New(config, os.Stdout)
	rep.PrintCheckResult(diffResult, sourcePath, targetPath)

	// Exit codes
	if diffResult.HasDrift {
		os.Exit(1)
	}
	return nil
}

func filterIgnoredKeys(envFile parser.EnvFile, ignoreKeys map[string]bool) parser.EnvFile {
	filtered := parser.EnvFile{
		Path:    envFile.Path,
		Entries: make(map[string]parser.EnvEntry),
		Order:   []string{},
	}

	for _, key := range envFile.Order {
		if !ignoreKeys[key] {
			filtered.Entries[key] = envFile.Entries[key]
			filtered.Order = append(filtered.Order, key)
		}
	}

	return filtered
}
