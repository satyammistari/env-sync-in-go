package fixer

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/satyammistari/env-sync/internal/differ"
	"github.com/satyammistari/env-sync/internal/parser"
)

var (
	// Pre-compiled regex patterns for performance
	dbURLPattern      = regexp.MustCompile(`(?i)^(DATABASE_URL|DB_URL|POSTGRES_URL|MYSQL_URL)$`)
	redisURLPattern   = regexp.MustCompile(`(?i)^REDIS_URL$`)
	mongoURLPattern   = regexp.MustCompile(`(?i)^(MONGODB_URL|MONGO_URL)$`)
	jwtSecretPattern  = regexp.MustCompile(`(?i)^(JWT_SECRET|JWT_KEY|TOKEN_SECRET)$`)
	secretKeyPattern  = regexp.MustCompile(`(?i)^(SECRET_KEY|APP_SECRET)$`)
	apiKeyPattern     = regexp.MustCompile(`(?i)^(API_KEY|APIKEY)$`)
	apiSecretPattern  = regexp.MustCompile(`(?i)^API_SECRET$`)
	portPattern       = regexp.MustCompile(`(?i)^PORT$`)
	hostPattern        = regexp.MustCompile(`(?i)^HOST$`)
	debugPattern       = regexp.MustCompile(`(?i)^(DEBUG|VERBOSE|ENABLE_.*)$`)
	logLevelPattern    = regexp.MustCompile(`(?i)^LOG_LEVEL$`)
	envPattern         = regexp.MustCompile(`(?i)^(NODE_ENV|APP_ENV|GO_ENV)$`)
	urlPattern         = regexp.MustCompile(`(?i)^(URL|ENDPOINT|BASE_URL)$`)
	emailPattern       = regexp.MustCompile(`(?i)^(EMAIL|SMTP_.*)$`)
	timeoutPattern     = regexp.MustCompile(`(?i)^TIMEOUT$`)
	maxPattern         = regexp.MustCompile(`(?i)^(MAX_.*|LIMIT_.*|.*_SIZE)$`)
	bucketPattern      = regexp.MustCompile(`(?i)^(BUCKET|S3_BUCKET)$`)
	regionPattern      = regexp.MustCompile(`(?i)^(REGION|AWS_REGION)$`)
)

// SuggestPlaceholder returns a smart placeholder value based on the key name
func SuggestPlaceholder(key string) string {
	// Check patterns in order (first match wins)
	switch {
	case dbURLPattern.MatchString(key):
		return "postgresql://user:password@localhost:5432/dbname"
	case redisURLPattern.MatchString(key):
		return "redis://localhost:6379"
	case mongoURLPattern.MatchString(key):
		return "mongodb://localhost:27017/dbname"
	case jwtSecretPattern.MatchString(key):
		return "your-256-bit-secret-here-min-32-chars"
	case secretKeyPattern.MatchString(key):
		return "your-secret-key-here"
	case apiKeyPattern.MatchString(key):
		return "your-api-key-here"
	case apiSecretPattern.MatchString(key):
		return "your-api-secret-here"
	case portPattern.MatchString(key):
		return "8080"
	case hostPattern.MatchString(key):
		return "localhost"
	case debugPattern.MatchString(key):
		return "false"
	case logLevelPattern.MatchString(key):
		return "info"
	case envPattern.MatchString(key):
		return "development"
	case urlPattern.MatchString(key):
		return "https://example.com"
	case emailPattern.MatchString(key):
		return "noreply@example.com"
	case timeoutPattern.MatchString(key):
		return "30s"
	case maxPattern.MatchString(key):
		return "100"
	case bucketPattern.MatchString(key):
		return "your-bucket-name"
	case regionPattern.MatchString(key):
		return "us-east-1"
	default:
		return "your-value-here"
	}
}

// ApplyFix generates updated content for the target file
func ApplyFix(source, target parser.EnvFile, suggest bool) (string, error) {
	// Get diff to find missing keys
	diffResult := differ.Diff(source, target)

	// Build result lines
	var resultLines []string

	// First, preserve all existing lines from target in order
	existingKeys := make(map[string]bool)
	for _, key := range target.Order {
		entry := target.Entries[key]
		existingKeys[key] = true

		// Reconstruct the line
		line := fmt.Sprintf("%s=%s", entry.Key, entry.Value)
		if entry.Comment != "" {
			line += " " + entry.Comment
		}
		resultLines = append(resultLines, line)
	}

	// Collect new keys to add
	var newKeys []string
	for _, key := range diffResult.MissingInTarget {
		if !existingKeys[key] {
			newKeys = append(newKeys, key)
		}
	}

	if len(newKeys) > 0 {
		// Sort new keys alphabetically
		sort.Strings(newKeys)

		// Add separator comment
		timestamp := time.Now().Format("2006-01-02")
		resultLines = append(resultLines, "")
		resultLines = append(resultLines, fmt.Sprintf("# Added by env-sync on %s", timestamp))

		// Add new keys with placeholder values
		for _, key := range newKeys {
			placeholder := "your-value-here"
			if suggest {
				placeholder = SuggestPlaceholder(key)
			}
			resultLines = append(resultLines, fmt.Sprintf("%s=%s", key, placeholder))
		}
	}

	return strings.Join(resultLines, "\n"), nil
}
