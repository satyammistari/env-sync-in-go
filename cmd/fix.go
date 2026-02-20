package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/satyammistari/env-sync/internal/fixer"
	"github.com/satyammistari/env-sync/internal/parser"
)

var (
	dryRun  bool
	suggest bool
	backup  bool
)

var fixCmd = &cobra.Command{
	Use:   "fix",
	Short: "Auto-update .env.example to match .env",
	RunE:  runFix,
}

func init() {
	fixCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without writing to disk")
	fixCmd.Flags().BoolVar(&suggest, "suggest", true, "Use pattern-based placeholder suggestions")
	fixCmd.Flags().BoolVar(&backup, "backup", true, "Create .env.example.bak before modifying")
	rootCmd.AddCommand(fixCmd)
}

func runFix(cmd *cobra.Command, args []string) error {
	// Parse both files
	sourceFile, err := parser.ParseFile(sourcePath)
	if err != nil {
		return fmt.Errorf("error parsing source file %s: %w", sourcePath, err)
	}

	targetFile, err := parser.ParseFile(targetPath)
	if err != nil {
		return fmt.Errorf("error parsing target file %s: %w", targetPath, err)
	}

	// Apply fix
	newContent, err := fixer.ApplyFix(sourceFile, targetFile, suggest)
	if err != nil {
		return fmt.Errorf("error applying fix: %w", err)
	}

	if dryRun {
		// Show preview
		fmt.Printf("Preview of changes to %s:\n\n", targetPath)
		
		// Parse the new content to show what would be added
		newFile, _ := parser.ParseString(newContent)
		oldKeys := make(map[string]bool)
		for _, key := range targetFile.Order {
			oldKeys[key] = true
		}

		var addedKeys []string
		for _, key := range newFile.Order {
			if !oldKeys[key] {
				addedKeys = append(addedKeys, key)
				entry := newFile.Entries[key]
				placeholder := fixer.SuggestPlaceholder(key)
				fmt.Printf("+ %s=%s\n", key, placeholder)
				if entry.Comment != "" {
					fmt.Printf("  %s\n", entry.Comment)
				}
			}
		}

		if len(addedKeys) == 0 {
			fmt.Println("No changes needed. Files are already in sync.")
		} else {
			fmt.Printf("\nWould add %d keys to %s\n", len(addedKeys), targetPath)
		}
		return nil
	}

	// Create backup if requested
	if backup {
		backupPath := targetPath + ".bak"
		targetContent, err := os.ReadFile(targetPath)
		if err == nil {
			if err := os.WriteFile(backupPath, targetContent, 0644); err != nil {
				return fmt.Errorf("error creating backup: %w", err)
			}
			fmt.Printf("Created backup: %s\n", backupPath)
		}
	}

	// Write updated content
	if err := os.WriteFile(targetPath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	fmt.Printf("Successfully updated %s\n", targetPath)
	return nil
}
