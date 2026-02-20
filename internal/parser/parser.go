package parser

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

// EnvFile represents a parsed .env file
type EnvFile struct {
	Path    string
	Entries map[string]EnvEntry
	Order   []string // Preserves insertion order
}

// EnvEntry represents a single key-value pair in a .env file
type EnvEntry struct {
	Key     string
	Value   string
	Comment string
	LineNum int
	IsEmpty bool
}

// ParseFile reads and parses a .env file from disk
func ParseFile(path string) (EnvFile, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return EnvFile{}, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	envFile, err := ParseString(string(content))
	if err != nil {
		return envFile, err
	}
	envFile.Path = path
	return envFile, nil
}

// ParseString parses .env file content from a string
func ParseString(content string) (EnvFile, error) {
	envFile := EnvFile{
		Entries: make(map[string]EnvEntry),
		Order:   []string{},
	}

	lines := strings.Split(content, "\n")
	seenKeys := make(map[string]int) // Track duplicate keys

	for lineNum, line := range lines {
		lineNum++ // 1-indexed line numbers
		line = strings.TrimRight(line, "\r")

		// Skip blank lines
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Handle full-line comments
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Parse the line
		entry, err := parseLine(line, lineNum)
		if err != nil {
			return EnvFile{}, fmt.Errorf("parse error at line %d: %w", lineNum, err)
		}

		// Skip if no key was found (shouldn't happen, but be safe)
		if entry.Key == "" {
			continue
		}

		// Handle duplicate keys (last value wins)
		if _, exists := seenKeys[entry.Key]; exists {
			// Remove old entry from order
			for i, k := range envFile.Order {
				if k == entry.Key {
					envFile.Order = append(envFile.Order[:i], envFile.Order[i+1:]...)
					break
				}
			}
		}
		seenKeys[entry.Key] = lineNum

		envFile.Entries[entry.Key] = entry
		envFile.Order = append(envFile.Order, entry.Key)
	}

	return envFile, nil
}

// parseLine parses a single line of a .env file
func parseLine(line string, lineNum int) (EnvEntry, error) {
	entry := EnvEntry{
		LineNum: lineNum,
		IsEmpty: false,
	}

	// Remove export prefix if present
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "export ") {
		line = strings.TrimSpace(line[7:])
	}

	// Find the equals sign
	eqIndex := strings.Index(line, "=")
	if eqIndex == -1 {
		return entry, fmt.Errorf("no '=' found")
	}

	// Extract key (trim whitespace)
	key := strings.TrimSpace(line[:eqIndex])
	if key == "" {
		return entry, fmt.Errorf("empty key")
	}

	entry.Key = key

	// Extract value and comment
	valuePart := line[eqIndex+1:]
	value, comment := parseValueAndComment(valuePart)

	entry.Value = value
	entry.Comment = comment
	entry.IsEmpty = value == ""

	return entry, nil
}

// parseValueAndComment extracts the value and inline comment from a value string
func parseValueAndComment(valuePart string) (string, string) {
	valuePart = strings.TrimLeft(valuePart, " \t")

	if valuePart == "" {
		return "", ""
	}

	// Check for quoted values
	if strings.HasPrefix(valuePart, `"`) {
		return parseQuotedValue(valuePart, `"`)
	}
	if strings.HasPrefix(valuePart, `'`) {
		return parseQuotedValue(valuePart, `'`)
	}

	// Handle multiline values with backslash continuation
	if strings.HasSuffix(valuePart, `\`) {
		// For simplicity, we'll handle single-line for now
		// Multiline would require reading multiple lines
		valuePart = strings.TrimSuffix(valuePart, `\`)
	}

	// Find inline comment (space before #)
	commentIndex := -1
	for i := 0; i < len(valuePart); i++ {
		if valuePart[i] == '#' && i > 0 && unicode.IsSpace(rune(valuePart[i-1])) {
			commentIndex = i
			break
		}
	}

	if commentIndex != -1 {
		value := strings.TrimRight(valuePart[:commentIndex], " \t")
		comment := valuePart[commentIndex:]
		return value, comment
	}

	return strings.TrimRight(valuePart, " \t"), ""
}

// parseQuotedValue extracts a quoted value (single or double quotes)
func parseQuotedValue(valuePart string, quote string) (string, string) {
	// Remove leading quote
	valuePart = valuePart[len(quote):]
	
	var result strings.Builder
	var escaped bool
	

	for i, char := range valuePart {
		if escaped {
			switch char {
			case 'n':
				result.WriteRune('\n')
			case 't':
				result.WriteRune('\t')
			case 'r':
				result.WriteRune('\r')
			case '\\':
				result.WriteRune('\\')
			case '"':
				result.WriteRune('"')
			case '\'':
				result.WriteRune('\'')
			default:
				result.WriteRune('\\')
				result.WriteRune(char)
			}
			escaped = false
			continue
		}

		if char == '\\' {
			escaped = true
			continue
		}

		if string(char) == quote {
			// Found closing quote
			remaining := valuePart[i+1:]
			// Check for comment after closing quote
			remaining = strings.TrimLeft(remaining, " \t")
			comment := ""
			if strings.HasPrefix(remaining, "#") {
				comment = remaining
			}
			return result.String(), comment
		}

		result.WriteRune(char)
	}

	// No closing quote found - return what we have (malformed, but don't fail)
	return result.String(), ""
}
