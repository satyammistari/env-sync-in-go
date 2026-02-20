package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/satyammistari/env-sync/internal/differ"
	"github.com/satyammistari/env-sync/internal/parser"
	"github.com/satyammistari/env-sync/internal/reporter"
)

var format string

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show a visual diff between .env and .env.example",
	RunE:  runDiff,
}

func init() {
	diffCmd.Flags().StringVar(&format, "format", "pretty", "Output format: pretty, json, or table")
	rootCmd.AddCommand(diffCmd)
}

func runDiff(cmd *cobra.Command, args []string) error {
	// Parse both files
	sourceFile, err := parser.ParseFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error parsing source file %s: %w", sourcePath, err)
	}

	targetFile, err := parser.ParseFile(targetPath)
	if err != nil {
		return fmt.Errorf("error parsing target file %s: %w", targetPath, err)
	}

	// Run differ
	diffResult := differ.Diff(sourceFile, targetFile)

	// Create reporter config
	config := reporter.Config{
		NoColor: noColor,
		CIMode:  false,
		Verbose: true,
	}

	rep := reporter.New(config, os.Stdout)

	switch format {
	case "json":
		return printJSONDiff(diffResult)
	case "table":
		return printTableDiff(diffResult, sourceFile, targetFile)
	default:
		rep.PrintDiffResult(diffResult, sourceFile, targetFile)
		return nil
	}
}

func printJSONDiff(result differ.DiffResult) error {
	output := map[string]interface{}{
		"missing_in_target": result.MissingInTarget,
		"missing_in_source": result.MissingInSource,
		"empty_in_target":   result.EmptyInTarget,
		"matched":           result.Matched,
		"total_source":      result.TotalSource,
		"total_target":      result.TotalTarget,
	}

	jsonBytes, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}

	fmt.Println(string(jsonBytes))
	return nil
}

func printTableDiff(result differ.DiffResult, source, target parser.EnvFile) error {
	fmt.Println("Key | Status | Present In")
	fmt.Println(strings.Repeat("-", 50))

	allKeys := make(map[string]bool)
	for key := range source.Entries {
		allKeys[key] = true
	}
	for key := range target.Entries {
		allKeys[key] = true
	}

	// Collect and sort keys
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

	for _, key := range keys {
		inSource := source.Entries[key].Value != ""
		inTarget := target.Entries[key].Value != ""
		
		var status string
		var presentIn string

		if inSource && inTarget {
			status = "MATCHED"
			presentIn = "Both"
		} else if inSource && !inTarget {
			status = "MISSING IN TARGET"
			presentIn = "Source only"
		} else if !inSource && inTarget {
			status = "MISSING IN SOURCE"
			presentIn = "Target only"
		} else {
			status = "EMPTY"
			presentIn = "Both (empty)"
		}

		fmt.Printf("%s | %s | %s\n", key, status, presentIn)
	}

	return nil
}
