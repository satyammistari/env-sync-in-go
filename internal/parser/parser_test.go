package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected EnvFile
		wantErr  bool
	}{
		{
			name:  "simple key value",
			input: "KEY=value",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "double quoted value with spaces",
			input: `KEY="value with spaces"`,
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value with spaces", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "single quoted value",
			input: `KEY='literal value'`,
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "literal value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "empty value",
			input: "KEY=",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "", IsEmpty: true},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "inline comment",
			input: "KEY=value # this is a comment",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", Comment: "# this is a comment", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "full line comment",
			input: "# this is a comment\nKEY=value",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "export prefix",
			input: "export KEY=value",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "leading whitespace on key",
			input: "  KEY=value",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "trailing whitespace on value",
			input: "KEY=value  ",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "blank line",
			input: "\nKEY=value\n",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "value with hash that is not a comment",
			input: "KEY=value#stillvalue",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value#stillvalue", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "key with numbers and underscores",
			input: "KEY_123=value",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY_123": {Key: "KEY_123", Value: "value", IsEmpty: false},
				},
				Order: []string{"KEY_123"},
			},
		},
		{
			name:  "quoted value with escaped quotes",
			input: `KEY="value with \"quotes\""`,
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: `value with "quotes"`, IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "multiple keys",
			input: "KEY1=value1\nKEY2=value2\nKEY3=value3",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY1": {Key: "KEY1", Value: "value1", IsEmpty: false},
					"KEY2": {Key: "KEY2", Value: "value2", IsEmpty: false},
					"KEY3": {Key: "KEY3", Value: "value3", IsEmpty: false},
				},
				Order: []string{"KEY1", "KEY2", "KEY3"},
			},
		},
		{
			name:  "duplicate keys - last wins",
			input: "KEY=first\nKEY=second",
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "second", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "empty file",
			input: "",
			expected: EnvFile{
				Entries: map[string]EnvEntry{},
				Order:   []string{},
			},
		},
		{
			name:  "file with only comments",
			input: "# comment 1\n# comment 2\n  # comment 3",
			expected: EnvFile{
				Entries: map[string]EnvEntry{},
				Order:   []string{},
			},
		},
		{
			name:  "quoted value with inline comment",
			input: `KEY="value" # comment`,
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value", Comment: "# comment", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
		{
			name:  "value with escaped newline",
			input: `KEY="value\nwith\nnewlines"`,
			expected: EnvFile{
				Entries: map[string]EnvEntry{
					"KEY": {Key: "KEY", Value: "value\nwith\nnewlines", IsEmpty: false},
				},
				Order: []string{"KEY"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseString(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, len(tt.expected.Entries), len(result.Entries), "entry count mismatch")

			for key, expectedEntry := range tt.expected.Entries {
				actualEntry, exists := result.Entries[key]
				require.True(t, exists, "key %s not found", key)
				assert.Equal(t, expectedEntry.Key, actualEntry.Key)
				assert.Equal(t, expectedEntry.Value, actualEntry.Value, "value mismatch for key %s", key)
				assert.Equal(t, expectedEntry.Comment, actualEntry.Comment, "comment mismatch for key %s", key)
				assert.Equal(t, expectedEntry.IsEmpty, actualEntry.IsEmpty, "IsEmpty mismatch for key %s", key)
			}

			assert.Equal(t, tt.expected.Order, result.Order, "order mismatch")
		})
	}
}

func TestParseFile_FileNotFound(t *testing.T) {
	_, err := ParseFile("/nonexistent/file.env")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read file")
}
