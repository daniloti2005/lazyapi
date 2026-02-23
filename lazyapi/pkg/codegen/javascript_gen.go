package codegen

import (
	"fmt"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// JavaScriptGenerator generates JavaScript code using fetch API
type JavaScriptGenerator struct{}

// Language returns the language
func (self *JavaScriptGenerator) Language() Language {
	return LangJavaScript
}

// Generate generates JavaScript code from a request
func (self *JavaScriptGenerator) Generate(req *collections.Request) string {
	var sb strings.Builder

	// URL
	url := req.URL.Raw
	if url == "" {
		url = "https://api.example.com"
	}
	sb.WriteString(fmt.Sprintf("const url = '%s';\n\n", url))

	// Options
	sb.WriteString("const options = {\n")
	sb.WriteString(fmt.Sprintf("  method: '%s',\n", req.Method))

	// Headers
	if len(req.Header) > 0 || req.Auth != nil {
		sb.WriteString("  headers: {\n")
		for _, header := range req.Header {
			if !header.Disabled {
				sb.WriteString(fmt.Sprintf("    '%s': '%s',\n", header.Key, header.Value))
			}
		}
		// Add auth header
		if req.Auth != nil {
			switch req.Auth.Type {
			case "bearer":
				token := getAuthValue(req.Auth.Bearer, "token")
				sb.WriteString(fmt.Sprintf("    'Authorization': 'Bearer %s',\n", token))
			case "apikey":
				key := getAuthValue(req.Auth.APIKey, "key")
				value := getAuthValue(req.Auth.APIKey, "value")
				in := getAuthValue(req.Auth.APIKey, "in")
				if in == "header" || in == "" {
					sb.WriteString(fmt.Sprintf("    '%s': '%s',\n", key, value))
				}
			case "basic":
				username := getAuthValue(req.Auth.Basic, "username")
				password := getAuthValue(req.Auth.Basic, "password")
				sb.WriteString(fmt.Sprintf("    'Authorization': 'Basic ' + btoa('%s:%s'),\n", username, password))
			}
		}
		sb.WriteString("  },\n")
	}

	// Body
	if req.Body != nil && req.Body.Raw != "" {
		sb.WriteString(fmt.Sprintf("  body: `%s`,\n", req.Body.Raw))
	}

	sb.WriteString("};\n\n")

	// Fetch
	sb.WriteString("fetch(url, options)\n")
	sb.WriteString("  .then(response => {\n")
	sb.WriteString("    console.log('Status:', response.status);\n")
	sb.WriteString("    return response.text();\n")
	sb.WriteString("  })\n")
	sb.WriteString("  .then(body => {\n")
	sb.WriteString("    console.log('Body:', body);\n")
	sb.WriteString("  })\n")
	sb.WriteString("  .catch(error => {\n")
	sb.WriteString("    console.error('Error:', error);\n")
	sb.WriteString("  });\n")

	return sb.String()
}
