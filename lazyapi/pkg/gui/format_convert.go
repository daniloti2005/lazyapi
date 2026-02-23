package gui

import (
	"encoding/json"
	"strings"

	"gopkg.in/yaml.v3"
)

// convertBodyFormat converts body content between formats (json, yaml, xml, text)
// Returns the converted content and true if successful, or original content and false if failed
func convertBodyFormat(content string, fromFormat, toFormat string) (string, bool) {
	if fromFormat == toFormat {
		return content, true
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return content, true
	}

	// Parse from source format to intermediate (map)
	var data interface{}
	var err error

	switch fromFormat {
	case "json":
		err = json.Unmarshal([]byte(content), &data)
	case "yaml":
		err = yaml.Unmarshal([]byte(content), &data)
	case "xml", "text", "html":
		// Cannot convert from these formats - return as-is
		return content, false
	default:
		return content, false
	}

	if err != nil {
		// Failed to parse - return original
		return content, false
	}

	// Convert to target format
	var result []byte

	switch toFormat {
	case "json":
		result, err = json.MarshalIndent(data, "", "  ")
	case "yaml":
		result, err = yaml.Marshal(data)
	case "xml", "text", "html":
		// Cannot convert to XML without schema - return JSON
		result, err = json.MarshalIndent(data, "", "  ")
	default:
		return content, false
	}

	if err != nil {
		return content, false
	}

	return string(result), true
}

// detectFormat tries to detect the format of the content
func detectFormat(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return "text"
	}

	// Check for JSON
	if (strings.HasPrefix(content, "{") && strings.HasSuffix(content, "}")) ||
		(strings.HasPrefix(content, "[") && strings.HasSuffix(content, "]")) {
		var js interface{}
		if json.Unmarshal([]byte(content), &js) == nil {
			return "json"
		}
	}

	// Check for XML
	if strings.HasPrefix(content, "<") && strings.Contains(content, ">") {
		return "xml"
	}

	// Check for YAML (has colons with values, no JSON braces)
	if strings.Contains(content, ":") && !strings.HasPrefix(content, "{") {
		var yml interface{}
		if yaml.Unmarshal([]byte(content), &yml) == nil {
			// Verify it's actually structured YAML, not just text with colons
			if _, ok := yml.(map[string]interface{}); ok {
				return "yaml"
			}
			if _, ok := yml.([]interface{}); ok {
				return "yaml"
			}
		}
	}

	return "text"
}

// formatJSON pretty-prints JSON content
func formatJSON(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return content
	}

	var data interface{}
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return content
	}

	result, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return content
	}

	return string(result)
}

// formatYAML normalizes YAML content
func formatYAML(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return content
	}

	var data interface{}
	if err := yaml.Unmarshal([]byte(content), &data); err != nil {
		return content
	}

	result, err := yaml.Marshal(data)
	if err != nil {
		return content
	}

	return string(result)
}
