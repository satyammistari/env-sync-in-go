package differ

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/satyammistari/env-sync/internal/parser"
)

func TestDiff(t *testing.T) {
	tests := []struct {
		name           string
		source         parser.EnvFile
		target         parser.EnvFile
		expectedDrift  bool
		expectedResult DiffResult
	}{
		{
			name: "identical files",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
				},
				Order: []string{"KEY1", "KEY2"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
				},
				Order: []string{"KEY1", "KEY2"},
			},
			expectedDrift: false,
			expectedResult: DiffResult{
				Matched:      []string{"KEY1", "KEY2"},
				TotalSource:  2,
				TotalTarget:  2,
				HasDrift:     false,
			},
		},
		{
			name: "source has extra keys",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
					"KEY3": {Key: "KEY3", Value: "value3"},
				},
				Order: []string{"KEY1", "KEY2", "KEY3"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
				},
				Order: []string{"KEY1", "KEY2"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				MissingInTarget: []string{"KEY3"},
				Matched:         []string{"KEY1", "KEY2"},
				TotalSource:     3,
				TotalTarget:     2,
				HasDrift:        true,
			},
		},
		{
			name: "target has extra keys",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
				},
				Order: []string{"KEY1"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
				},
				Order: []string{"KEY1", "KEY2"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				MissingInSource: []string{"KEY2"},
				Matched:         []string{"KEY1"},
				TotalSource:     1,
				TotalTarget:     2,
				HasDrift:        true,
			},
		},
		{
			name: "key empty in target",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
				},
				Order: []string{"KEY1"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "", IsEmpty: true},
				},
				Order: []string{"KEY1"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				EmptyInTarget: []string{"KEY1"},
				TotalSource:   1,
				TotalTarget:   1,
				HasDrift:      true,
			},
		},
		{
			name: "key empty in source",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "", IsEmpty: true},
				},
				Order: []string{"KEY1"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
				},
				Order: []string{"KEY1"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				EmptyInSource: []string{"KEY1"},
				EmptyInTarget: []string{},
				TotalSource:   1,
				TotalTarget:   1,
				HasDrift:      false, // Empty in source doesn't count as drift
			},
		},
		{
			name: "both empty",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "", IsEmpty: true},
				},
				Order: []string{"KEY1"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "", IsEmpty: true},
				},
				Order: []string{"KEY1"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				EmptyInSource: []string{"KEY1"},
				EmptyInTarget: []string{"KEY1"},
				TotalSource:   1,
				TotalTarget:   1,
				HasDrift:      true,
			},
		},
		{
			name: "empty source and target",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{},
				Order:   []string{},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{},
				Order:   []string{},
			},
			expectedDrift: false,
			expectedResult: DiffResult{
				TotalSource: 0,
				TotalTarget: 0,
				HasDrift:   false,
			},
		},
		{
			name: "complex scenario",
			source: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: "value2"},
					"KEY3": {Key: "KEY3", Value: "value3"},
					"KEY4": {Key: "KEY4", Value: ""},
				},
				Order: []string{"KEY1", "KEY2", "KEY3", "KEY4"},
			},
			target: parser.EnvFile{
				Entries: map[string]parser.EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1"},
					"KEY2": {Key: "KEY2", Value: ""},
					"KEY5": {Key: "KEY5", Value: "value5"},
				},
				Order: []string{"KEY1", "KEY2", "KEY5"},
			},
			expectedDrift: true,
			expectedResult: DiffResult{
				MissingInTarget: []string{"KEY3", "KEY4"},
				MissingInSource: []string{"KEY5"},
				EmptyInTarget:   []string{"KEY2"},
				EmptyInSource:   []string{"KEY4"},
				Matched:         []string{"KEY1"},
				TotalSource:     4,
				TotalTarget:     3,
				HasDrift:        true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Diff(tt.source, tt.target)

			assert.Equal(t, tt.expectedDrift, result.HasDrift, "HasDrift mismatch")
			assert.Equal(t, tt.expectedResult.TotalSource, result.TotalSource, "TotalSource mismatch")
			assert.Equal(t, tt.expectedResult.TotalTarget, result.TotalTarget, "TotalTarget mismatch")

			assert.ElementsMatch(t, tt.expectedResult.MissingInTarget, result.MissingInTarget, "MissingInTarget mismatch")
			assert.ElementsMatch(t, tt.expectedResult.MissingInSource, result.MissingInSource, "MissingInSource mismatch")
			assert.ElementsMatch(t, tt.expectedResult.EmptyInTarget, result.EmptyInTarget, "EmptyInTarget mismatch")
			assert.ElementsMatch(t, tt.expectedResult.EmptyInSource, result.EmptyInSource, "EmptyInSource mismatch")
			assert.ElementsMatch(t, tt.expectedResult.Matched, result.Matched, "Matched mismatch")
		})
	}
}
