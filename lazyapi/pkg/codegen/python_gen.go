package codegen

import (
	"fmt"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// PythonGenerator generates Python code using requests library
type PythonGenerator struct{}

// Language returns the language
func (self *PythonGenerator) Language() Language {
	return LangPython
}

// Generate generates Python code from a request
func (self *PythonGenerator) Generate(req *collections.Request) string {
	var sb strings.Builder

	sb.WriteString("import requests\n\n")

	// URL
	url := req.URL.Raw
	if url == "" {
		url = "https://api.example.com"
	}
	sb.WriteString(fmt.Sprintf("url = \"%s\"\n\n", url))

	// Headers
	if len(req.Header) > 0 || req.Auth != nil {
		sb.WriteString("headers = {\n")
		for _, header := range req.Header {
			if !header.Disabled {
				sb.WriteString(fmt.Sprintf("    \"%s\": \"%s\",\n", header.Key, header.Value))
			}
		}
		// Add auth header if bearer
		if req.Auth != nil && req.Auth.Type == "bearer" {
			token := getAuthValue(req.Auth.Bearer, "token")
			sb.WriteString(fmt.Sprintf("    \"Authorization\": \"Bearer %s\",\n", token))
		}
		if req.Auth != nil && req.Auth.Type == "apikey" {
			key := getAuthValue(req.Auth.APIKey, "key")
			value := getAuthValue(req.Auth.APIKey, "value")
			in := getAuthValue(req.Auth.APIKey, "in")
			if in == "header" || in == "" {
				sb.WriteString(fmt.Sprintf("    \"%s\": \"%s\",\n", key, value))
			}
		}
		sb.WriteString("}\n\n")
	}

	// Body
	if req.Body != nil && req.Body.Raw != "" {
		// Check if JSON
		if strings.Contains(req.Body.Raw, "{") {
			sb.WriteString(fmt.Sprintf("payload = '''%s'''\n\n", req.Body.Raw))
		} else {
			sb.WriteString(fmt.Sprintf("payload = \"%s\"\n\n", req.Body.Raw))
		}
	}

	// Auth (basic)
	if req.Auth != nil && req.Auth.Type == "basic" {
		username := getAuthValue(req.Auth.Basic, "username")
		password := getAuthValue(req.Auth.Basic, "password")
		sb.WriteString(fmt.Sprintf("auth = (\"%s\", \"%s\")\n\n", username, password))
	}

	// Request
	method := strings.ToLower(req.Method)
	sb.WriteString(fmt.Sprintf("response = requests.%s(\n", method))
	sb.WriteString("    url,\n")

	if len(req.Header) > 0 || req.Auth != nil {
		sb.WriteString("    headers=headers,\n")
	}

	if req.Body != nil && req.Body.Raw != "" {
		if strings.Contains(req.Body.Raw, "{") {
			sb.WriteString("    data=payload,\n")
		} else {
			sb.WriteString("    data=payload,\n")
		}
	}

	if req.Auth != nil && req.Auth.Type == "basic" {
		sb.WriteString("    auth=auth,\n")
	}

	sb.WriteString(")\n\n")

	// Response
	sb.WriteString("print(f\"Status: {response.status_code}\")\n")
	sb.WriteString("print(f\"Body: {response.text}\")\n")

	return sb.String()
}
