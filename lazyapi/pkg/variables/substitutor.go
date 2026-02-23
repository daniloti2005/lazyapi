package variables

import (
	"regexp"
	"strings"
)

var variablePattern = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// Substitute replaces all {{variable}} occurrences in text with their values
func Substitute(text string, variables map[string]string) string {
	if text == "" || len(variables) == 0 {
		return text
	}

	return variablePattern.ReplaceAllStringFunc(text, func(match string) string {
		// Extract variable name (remove {{ and }})
		varName := strings.TrimSpace(match[2 : len(match)-2])

		if value, ok := variables[varName]; ok {
			return value
		}
		// Return original if not found
		return match
	})
}

// SubstituteAll replaces variables in multiple strings
func SubstituteAll(texts []string, variables map[string]string) []string {
	result := make([]string, len(texts))
	for i, text := range texts {
		result[i] = Substitute(text, variables)
	}
	return result
}

// FindVariables extracts all variable names from text
func FindVariables(text string) []string {
	matches := variablePattern.FindAllStringSubmatch(text, -1)
	if matches == nil {
		return nil
	}

	var vars []string
	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) >= 2 {
			varName := strings.TrimSpace(match[1])
			if !seen[varName] {
				vars = append(vars, varName)
				seen[varName] = true
			}
		}
	}
	return vars
}

// FindUnresolvedVariables returns variables that are not in the provided map
func FindUnresolvedVariables(text string, variables map[string]string) []string {
	allVars := FindVariables(text)
	var unresolved []string
	for _, v := range allVars {
		if _, ok := variables[v]; !ok {
			unresolved = append(unresolved, v)
		}
	}
	return unresolved
}

// HasVariables checks if text contains any {{variable}} patterns
func HasVariables(text string) bool {
	return variablePattern.MatchString(text)
}
