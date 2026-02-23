package variables

import (
	"bufio"
	"os"
	"strings"
)

// ParseDotEnv parses a .env file and returns variables
func ParseDotEnv(path string) ([]Variable, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ParseDotEnvReader(bufio.NewScanner(file))
}

// ParseDotEnvReader parses .env content from a scanner
func ParseDotEnvReader(scanner *bufio.Scanner) ([]Variable, error) {
	var variables []Variable

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove surrounding quotes if present
		value = unquote(value)

		if key != "" {
			variables = append(variables, Variable{
				Key:     key,
				Value:   value,
				Type:    "string",
				Enabled: true,
			})
		}
	}

	return variables, scanner.Err()
}

// ParseDotEnvString parses .env content from a string
func ParseDotEnvString(content string) ([]Variable, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	return ParseDotEnvReader(scanner)
}

// unquote removes surrounding quotes from a string
func unquote(s string) string {
	if len(s) < 2 {
		return s
	}

	// Check for double quotes
	if s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}

	// Check for single quotes
	if s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}

	return s
}

// FormatDotEnv converts variables to .env format string
func FormatDotEnv(variables []Variable) string {
	var lines []string
	for _, v := range variables {
		if v.Key != "" {
			// Quote value if it contains spaces or special chars
			value := v.Value
			if strings.ContainsAny(value, " \t\n\"'") {
				value = "\"" + strings.ReplaceAll(value, "\"", "\\\"") + "\""
			}
			lines = append(lines, v.Key+"="+value)
		}
	}
	return strings.Join(lines, "\n")
}
