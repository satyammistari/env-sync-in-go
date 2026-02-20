package differ

import (
	"sort"

	"github.com/satyammistari/env-sync/internal/parser"
)

// DiffResult contains the results of comparing two EnvFile structures
type DiffResult struct {
	MissingInTarget []string // Keys in source (.env), not in target (.env.example)
	MissingInSource []string // Keys in target (.env.example), not in source (.env)
	EmptyInTarget   []string // Key exists in target but value is blank
	EmptyInSource   []string // Key exists in source but value is blank
	Matched          []string // Present and non-empty in both
	TotalSource      int
	TotalTarget      int
	HasDrift         bool // true if any drift detected
}

// Diff compares two EnvFile structures and returns a DiffResult
func Diff(source, target parser.EnvFile) DiffResult {
	result := DiffResult{
		MissingInTarget: []string{},
		MissingInSource: []string{},
		EmptyInTarget:   []string{},
		EmptyInSource:   []string{},
		Matched:         []string{},
	}

	result.TotalSource = len(source.Entries)
	result.TotalTarget = len(target.Entries)

	// Find keys in source but not in target
	for key := range source.Entries {
		if _, exists := target.Entries[key]; !exists {
			result.MissingInTarget = append(result.MissingInTarget, key)
		}
	}

	// Find keys in target but not in source
	for key := range target.Entries {
		if _, exists := source.Entries[key]; !exists {
			result.MissingInSource = append(result.MissingInSource, key)
		}
	}

	// Find keys present in both
	for key, sourceEntry := range source.Entries {
		targetEntry, exists := target.Entries[key]
		if !exists {
			continue // Already handled in MissingInTarget
		}

		sourceEmpty := sourceEntry.Value == "" || sourceEntry.IsEmpty
		targetEmpty := targetEntry.Value == "" || targetEntry.IsEmpty

		if sourceEmpty && targetEmpty {
			// Both empty - consider as matched but empty
			result.EmptyInSource = append(result.EmptyInSource, key)
			result.EmptyInTarget = append(result.EmptyInTarget, key)
		} else if sourceEmpty {
			result.EmptyInSource = append(result.EmptyInSource, key)
		} else if targetEmpty {
			result.EmptyInTarget = append(result.EmptyInTarget, key)
		} else {
			// Both have non-empty values
			result.Matched = append(result.Matched, key)
		}
	}

	// Sort all slices alphabetically for consistent output
	sort.Strings(result.MissingInTarget)
	sort.Strings(result.MissingInSource)
	sort.Strings(result.EmptyInTarget)
	sort.Strings(result.EmptyInSource)
	sort.Strings(result.Matched)

	// Determine if there's drift
	result.HasDrift = len(result.MissingInTarget) > 0 ||
		len(result.MissingInSource) > 0 ||
		len(result.EmptyInTarget) > 0

	return result
}
