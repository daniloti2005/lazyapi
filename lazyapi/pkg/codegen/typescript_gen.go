package codegen

import (
	"fmt"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// TypeScriptGenerator generates TypeScript code using fetch API
type TypeScriptGenerator struct{}

// Language returns the language
func (self *TypeScriptGenerator) Language() Language {
	return LangTypeScript
}

// Generate generates TypeScript code from a request
func (self *TypeScriptGenerator) Generate(req *collections.Request) string {
	var sb strings.Builder

	// Interface for response
	sb.WriteString("interface ApiResponse {\n")
	sb.WriteString("  status: number;\n")
	sb.WriteString("  body: string;\n")
	sb.WriteString("}\n\n")

	// Function
	sb.WriteString("async function makeRequest(): Promise<ApiResponse> {\n")

	// URL
	url := req.URL.Raw
	if url == "" {
		url = "https://api.example.com"
	}
	sb.WriteString(fmt.Sprintf("  const url: string = '%s';\n\n", url))

	// Options
	sb.WriteString("  const options: RequestInit = {\n")
	sb.WriteString(fmt.Sprintf("    method: '%s',\n", req.Method))

	// Headers
	if len(req.Header) > 0 || req.Auth != nil {
		sb.WriteString("    headers: {\n")
		for _, header := range req.Header {
			if !header.Disabled {
				sb.WriteString(fmt.Sprintf("      '%s': '%s',\n", header.Key, header.Value))
			}
		}
		// Add auth header
		if req.Auth != nil {
			switch req.Auth.Type {
			case "bearer":
				token := getAuthValue(req.Auth.Bearer, "token")
				sb.WriteString(fmt.Sprintf("      'Authorization': 'Bearer %s',\n", token))
			case "apikey":
				key := getAuthValue(req.Auth.APIKey, "key")
				value := getAuthValue(req.Auth.APIKey, "value")
				in := getAuthValue(req.Auth.APIKey, "in")
				if in == "header" || in == "" {
					sb.WriteString(fmt.Sprintf("      '%s': '%s',\n", key, value))
				}
			case "basic":
				username := getAuthValue(req.Auth.Basic, "username")
				password := getAuthValue(req.Auth.Basic, "password")
				sb.WriteString(fmt.Sprintf("      'Authorization': `Basic ${btoa('%s:%s')}`,\n", username, password))
			}
		}
		sb.WriteString("    },\n")
	}

	// Body
	if req.Body != nil && req.Body.Raw != "" {
		sb.WriteString(fmt.Sprintf("    body: `%s`,\n", req.Body.Raw))
	}

	sb.WriteString("  };\n\n")

	// Fetch
	sb.WriteString("  const response = await fetch(url, options);\n")
	sb.WriteString("  const body = await response.text();\n\n")
	sb.WriteString("  return {\n")
	sb.WriteString("    status: response.status,\n")
	sb.WriteString("    body: body,\n")
	sb.WriteString("  };\n")
	sb.WriteString("}\n\n")

	// Main execution
	sb.WriteString("// Execute\n")
	sb.WriteString("makeRequest()\n")
	sb.WriteString("  .then(result => {\n")
	sb.WriteString("    console.log('Status:', result.status);\n")
	sb.WriteString("    console.log('Body:', result.body);\n")
	sb.WriteString("  })\n")
	sb.WriteString("  .catch(error => {\n")
	sb.WriteString("    console.error('Error:', error);\n")
	sb.WriteString("  });\n")

	return sb.String()
}
