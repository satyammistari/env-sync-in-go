package fixer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/satyammistari/env-sync/internal/parser"
)

func TestSuggestPlaceholder(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		expected  string
	}{
		{
			name:     "database URL",
			key:      "DATABASE_URL",
			expected: "postgresql://user:password@localhost:5432/dbname",
		},
		{
			name:     "redis URL",
			key:      "REDIS_URL",
			expected: "redis://localhost:6379",
		},
		{
			name:     "JWT secret",
			key:      "JWT_SECRET",
			expected: "your-256-bit-secret-here-min-32-chars",
		},
		{
			name:     "API key",
			key:      "API_KEY",
			expected: "your-api-key-here",
		},
		{
			name:     "port",
			key:      "PORT",
			expected: "8080",
		},
		{
			name:     "debug flag",
			key:      "DEBUG",
			expected: "false",
		},
		{
			name:     "node env",
			key:      "NODE_ENV",
			expected: "development",
		},
		{
			name:     "max connections",
			key:      "MAX_CONNECTIONS",
			expected: "100",
		},
		{
			name:     "AWS region",
			key:      "AWS_REGION",
			expected: "us-east-1",
		},
		{
			name:     "unknown key",
			key:      "UNKNOWN_KEY",
			expected: "your-value-here",
		},
		{
			name:     "case insensitive - db_url",
			key:      "db_url",
			expected: "postgresql://user:password@localhost:5432/dbname",
		},
		{
			name:     "enable feature flag",
			key:      "ENABLE_FEATURE_X",
			expected: "false",
		},
		{
			name:     "smtp email",
			key:      "SMTP_HOST",
			expected: "noreply@example.com",
		},
		{
			name:     "timeout",
			key:      "TIMEOUT",
			expected: "30s",
		},
		{
			name:     "mongodb URL",
			key:      "MONGO_URL",
			expected: "mongodb://localhost:27017/dbname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SuggestPlaceholder(tt.key)
			assert.Equal(t, tt.expected, result, "placeholder mismatch for key %s", tt.key)
		})
	}
}

func TestApplyFix(t *testing.T) {
	t.Run("adds missing keys with suggestions", func(t *testing.T) {
		source := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"EXISTING": {Key: "EXISTING", Value: "value1"},
				"NEW_KEY":  {Key: "NEW_KEY", Value: "secret123"},
			},
			Order: []string{"EXISTING", "NEW_KEY"},
		}

		target := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"EXISTING": {Key: "EXISTING", Value: "value1"},
			},
			Order: []string{"EXISTING"},
		}

		result, err := ApplyFix(source, target, true)
		assert.NoError(t, err)
		assert.Contains(t, result, "EXISTING=value1")
		assert.Contains(t, result, "NEW_KEY=")
		assert.Contains(t, result, "Added by env-sync")
		// Verify real value is NOT copied
		assert.NotContains(t, result, "secret123")
	})

	t.Run("preserves existing order", func(t *testing.T) {
		source := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"KEY1": {Key: "KEY1", Value: "value1"},
				"KEY2": {Key: "KEY2", Value: "value2"},
				"KEY3": {Key: "KEY3", Value: "value3"},
			},
			Order: []string{"KEY1", "KEY2", "KEY3"},
		}

		target := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"KEY1": {Key: "KEY1", Value: "value1"},
				"KEY3": {Key: "KEY3", Value: "value3"},
			},
			Order: []string{"KEY1", "KEY3"},
		}

		result, err := ApplyFix(source, target, true)
		assert.NoError(t, err)
		
		// KEY1 should appear before KEY3
		key1Index := -1
		key3Index := -1
		lines := strings.Split(result, "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "KEY1=") {
				key1Index = i
			}
			if strings.HasPrefix(line, "KEY3=") {
				key3Index = i
			}
		}
		assert.True(t, key1Index < key3Index, "KEY1 should appear before KEY3")
	})

	t.Run("no changes when files match", func(t *testing.T) {
		source := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"KEY1": {Key: "KEY1", Value: "value1"},
			},
			Order: []string{"KEY1"},
		}

		target := parser.EnvFile{
			Entries: map[string]parser.EnvEntry{
				"KEY1": {Key: "KEY1", Value: "value1"},
			},
			Order: []string{"KEY1"},
		}

		result, err := ApplyFix(source, target, true)
		assert.NoError(t, err)
		assert.Contains(t, result, "KEY1=value1")
		assert.NotContains(t, result, "Added by env-sync")
	})
}
