package gui

import (
	"regexp"
	"strings"
)

// highlightJSON applies syntax highlighting to JSON text for tview
func highlightJSON(input string) string {
	if input == "" {
		return input
	}

	var result strings.Builder
	inString := false
	isKey := false
	escape := false

	for i := 0; i < len(input); i++ {
		c := input[i]

		if escape {
			result.WriteByte(c)
			escape = false
			continue
		}

		if c == '\\' && inString {
			result.WriteByte(c)
			escape = true
			continue
		}

		switch c {
		case '"':
			if inString {
				// End of string
				result.WriteByte(c)
				result.WriteString("[white]")
				inString = false
				isKey = false
			} else {
				// Start of string - check if it's a key
				isKey = isJSONKey(input, i)
				if isKey {
					result.WriteString("[yellow]")
				} else {
					result.WriteString("[green]")
				}
				result.WriteByte(c)
				inString = true
			}
		case ':':
			if !inString {
				result.WriteString("[white]")
				result.WriteByte(c)
			} else {
				result.WriteByte(c)
			}
		case '{', '}', '[', ']':
			if !inString {
				result.WriteString("[white]")
				result.WriteByte(c)
			} else {
				result.WriteByte(c)
			}
		case ',':
			if !inString {
				result.WriteString("[white]")
				result.WriteByte(c)
			} else {
				result.WriteByte(c)
			}
		default:
			if !inString {
				// Check for numbers, true, false, null
				if isNumberStart(c) || c == 't' || c == 'f' || c == 'n' {
					word, length := extractWord(input, i)
					if isNumber(word) {
						result.WriteString("[cyan]")
						result.WriteString(word)
						result.WriteString("[white]")
						i += length - 1
						continue
					} else if word == "true" || word == "false" {
						result.WriteString("[magenta]")
						result.WriteString(word)
						result.WriteString("[white]")
						i += length - 1
						continue
					} else if word == "null" {
						result.WriteString("[gray]")
						result.WriteString(word)
						result.WriteString("[white]")
						i += length - 1
						continue
					}
				}
			}
			result.WriteByte(c)
		}
	}

	return result.String()
}

// isJSONKey checks if the string starting at position i is a JSON key
func isJSONKey(input string, start int) bool {
	// Find the end of the string
	escape := false
	for i := start + 1; i < len(input); i++ {
		c := input[i]
		if escape {
			escape = false
			continue
		}
		if c == '\\' {
			escape = true
			continue
		}
		if c == '"' {
			// Check what comes after the closing quote
			for j := i + 1; j < len(input); j++ {
				if input[j] == ' ' || input[j] == '\t' || input[j] == '\n' || input[j] == '\r' {
					continue
				}
				return input[j] == ':'
			}
			return false
		}
	}
	return false
}

func isNumberStart(c byte) bool {
	return (c >= '0' && c <= '9') || c == '-'
}

func extractWord(input string, start int) (string, int) {
	end := start
	for end < len(input) {
		c := input[end]
		if c == ',' || c == '}' || c == ']' || c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			break
		}
		end++
	}
	return input[start:end], end - start
}

var numberRegex = regexp.MustCompile(`^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$`)

func isNumber(s string) bool {
	return numberRegex.MatchString(s)
}
