package variables

import (
	"testing"
)

func TestSubstitute(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		variables map[string]string
		expected  string
	}{
		{
			name:      "simple substitution",
			text:      "{{base_url}}/api/users",
			variables: map[string]string{"base_url": "https://api.example.com"},
			expected:  "https://api.example.com/api/users",
		},
		{
			name:      "multiple variables",
			text:      "{{base_url}}/{{version}}/users",
			variables: map[string]string{"base_url": "https://api.example.com", "version": "v1"},
			expected:  "https://api.example.com/v1/users",
		},
		{
			name:      "variable with spaces",
			text:      "{{ base_url }}/api",
			variables: map[string]string{"base_url": "https://api.example.com"},
			expected:  "https://api.example.com/api",
		},
		{
			name:      "unresolved variable",
			text:      "{{base_url}}/{{unknown}}",
			variables: map[string]string{"base_url": "https://api.example.com"},
			expected:  "https://api.example.com/{{unknown}}",
		},
		{
			name:      "no variables",
			text:      "https://api.example.com/users",
			variables: map[string]string{"base_url": "https://api.example.com"},
			expected:  "https://api.example.com/users",
		},
		{
			name:      "empty text",
			text:      "",
			variables: map[string]string{"base_url": "https://api.example.com"},
			expected:  "",
		},
		{
			name:      "empty variables",
			text:      "{{base_url}}/api",
			variables: map[string]string{},
			expected:  "{{base_url}}/api",
		},
		{
			name:      "json body",
			text:      `{"token": "{{token}}", "user": "{{username}}"}`,
			variables: map[string]string{"token": "abc123", "username": "john"},
			expected:  `{"token": "abc123", "user": "john"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Substitute(tt.text, tt.variables)
			if result != tt.expected {
				t.Errorf("Substitute() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFindVariables(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected []string
	}{
		{
			name:     "single variable",
			text:     "{{base_url}}/api",
			expected: []string{"base_url"},
		},
		{
			name:     "multiple variables",
			text:     "{{base_url}}/{{version}}/users",
			expected: []string{"base_url", "version"},
		},
		{
			name:     "duplicate variables",
			text:     "{{token}} and {{token}} again",
			expected: []string{"token"},
		},
		{
			name:     "no variables",
			text:     "https://api.example.com",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindVariables(tt.text)
			if len(result) != len(tt.expected) {
				t.Errorf("FindVariables() = %v, want %v", result, tt.expected)
				return
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("FindVariables()[%d] = %q, want %q", i, v, tt.expected[i])
				}
			}
		})
	}
}

func TestFindUnresolvedVariables(t *testing.T) {
	text := "{{base_url}}/{{version}}/{{unknown}}"
	variables := map[string]string{"base_url": "https://api.example.com", "version": "v1"}

	unresolved := FindUnresolvedVariables(text, variables)
	if len(unresolved) != 1 || unresolved[0] != "unknown" {
		t.Errorf("FindUnresolvedVariables() = %v, want [unknown]", unresolved)
	}
}

func TestHasVariables(t *testing.T) {
	if !HasVariables("{{base_url}}/api") {
		t.Error("HasVariables() should return true for text with variables")
	}
	if HasVariables("https://api.example.com") {
		t.Error("HasVariables() should return false for text without variables")
	}
}

func TestEnvironmentSet(t *testing.T) {
	envSet := NewEnvironmentSet()

	// Test default environment
	if envSet.Active != "default" {
		t.Errorf("Active = %q, want 'default'", envSet.Active)
	}

	// Test add environment
	if !envSet.AddEnvironment("dev") {
		t.Error("AddEnvironment should return true for new environment")
	}
	if envSet.AddEnvironment("dev") {
		t.Error("AddEnvironment should return false for duplicate")
	}

	// Test set active
	if !envSet.SetActive("dev") {
		t.Error("SetActive should return true for existing environment")
	}
	if envSet.Active != "dev" {
		t.Errorf("Active = %q, want 'dev'", envSet.Active)
	}

	// Test set variable
	envSet.SetVariable("base_url", "http://localhost:3000")
	env := envSet.GetActiveEnvironment()
	if len(env.Values) != 1 || env.Values[0].Value != "http://localhost:3000" {
		t.Error("SetVariable did not set correctly")
	}

	// Test set global
	envSet.SetGlobal("app_name", "MyApp")
	if len(envSet.Globals) != 1 || envSet.Globals[0].Value != "MyApp" {
		t.Error("SetGlobal did not set correctly")
	}

	// Test GetAllVariables (env overrides global)
	envSet.SetGlobal("base_url", "https://global.example.com")
	vars := envSet.GetAllVariables()
	if vars["base_url"] != "http://localhost:3000" {
		t.Errorf("GetAllVariables base_url = %q, want 'http://localhost:3000' (env should override global)", vars["base_url"])
	}
	if vars["app_name"] != "MyApp" {
		t.Errorf("GetAllVariables app_name = %q, want 'MyApp'", vars["app_name"])
	}

	// Test delete variable
	if !envSet.DeleteVariable("base_url") {
		t.Error("DeleteVariable should return true for existing variable")
	}
	if envSet.DeleteVariable("nonexistent") {
		t.Error("DeleteVariable should return false for nonexistent variable")
	}

	// Test delete environment
	if !envSet.DeleteEnvironment("dev") {
		t.Error("DeleteEnvironment should return true for existing environment")
	}
	if envSet.Active != "default" {
		t.Errorf("After deleting active, Active = %q, want 'default'", envSet.Active)
	}
}

func TestParseDotEnvString(t *testing.T) {
	content := `
# This is a comment
BASE_URL=https://api.example.com
TOKEN="secret-token-123"
EMPTY=
SPACED_VALUE='hello world'
NO_QUOTES=simple_value
`

	vars, err := ParseDotEnvString(content)
	if err != nil {
		t.Fatalf("ParseDotEnvString error: %v", err)
	}

	expected := map[string]string{
		"BASE_URL":     "https://api.example.com",
		"TOKEN":        "secret-token-123",
		"EMPTY":        "",
		"SPACED_VALUE": "hello world",
		"NO_QUOTES":    "simple_value",
	}

	if len(vars) != len(expected) {
		t.Errorf("ParseDotEnvString returned %d vars, want %d", len(vars), len(expected))
	}

	for _, v := range vars {
		if expectedVal, ok := expected[v.Key]; ok {
			if v.Value != expectedVal {
				t.Errorf("Variable %q = %q, want %q", v.Key, v.Value, expectedVal)
			}
		} else {
			t.Errorf("Unexpected variable: %q", v.Key)
		}
	}
}

func TestFormatDotEnv(t *testing.T) {
	vars := []Variable{
		{Key: "BASE_URL", Value: "https://api.example.com"},
		{Key: "TOKEN", Value: "secret"},
		{Key: "WITH_SPACE", Value: "hello world"},
	}

	result := FormatDotEnv(vars)
	expected := `BASE_URL=https://api.example.com
TOKEN=secret
WITH_SPACE="hello world"`

	if result != expected {
		t.Errorf("FormatDotEnv() = %q, want %q", result, expected)
	}
}
