package codegen

import (
	"fmt"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// GoGenerator generates Go code using net/http
type GoGenerator struct{}

// Language returns the language
func (self *GoGenerator) Language() Language {
	return LangGo
}

// Generate generates Go code from a request
func (self *GoGenerator) Generate(req *collections.Request) string {
	var sb strings.Builder

	sb.WriteString("package main\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"fmt\"\n")
	sb.WriteString("\t\"io\"\n")
	sb.WriteString("\t\"net/http\"\n")
	if req.Body != nil && req.Body.Raw != "" {
		sb.WriteString("\t\"strings\"\n")
	}
	sb.WriteString(")\n\n")

	sb.WriteString("func main() {\n")

	// URL
	url := req.URL.Raw
	if url == "" {
		url = "https://api.example.com"
	}

	// Body
	if req.Body != nil && req.Body.Raw != "" {
		sb.WriteString(fmt.Sprintf("\tbody := strings.NewReader(`%s`)\n\n", req.Body.Raw))
		sb.WriteString(fmt.Sprintf("\treq, err := http.NewRequest(\"%s\", \"%s\", body)\n", req.Method, url))
	} else {
		sb.WriteString(fmt.Sprintf("\treq, err := http.NewRequest(\"%s\", \"%s\", nil)\n", req.Method, url))
	}

	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tpanic(err)\n")
	sb.WriteString("\t}\n\n")

	// Headers
	for _, header := range req.Header {
		if !header.Disabled {
			sb.WriteString(fmt.Sprintf("\treq.Header.Set(\"%s\", \"%s\")\n", header.Key, header.Value))
		}
	}

	// Auth
	if req.Auth != nil {
		self.generateAuth(&sb, req.Auth)
	}

	if len(req.Header) > 0 || req.Auth != nil {
		sb.WriteString("\n")
	}

	// Execute request
	sb.WriteString("\tclient := &http.Client{}\n")
	sb.WriteString("\tresp, err := client.Do(req)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tpanic(err)\n")
	sb.WriteString("\t}\n")
	sb.WriteString("\tdefer resp.Body.Close()\n\n")

	// Read response
	sb.WriteString("\tbodyBytes, err := io.ReadAll(resp.Body)\n")
	sb.WriteString("\tif err != nil {\n")
	sb.WriteString("\t\tpanic(err)\n")
	sb.WriteString("\t}\n\n")

	sb.WriteString("\tfmt.Printf(\"Status: %s\\n\", resp.Status)\n")
	sb.WriteString("\tfmt.Printf(\"Body: %s\\n\", string(bodyBytes))\n")
	sb.WriteString("}\n")

	return sb.String()
}

func (self *GoGenerator) generateAuth(sb *strings.Builder, auth *collections.Auth) {
	switch auth.Type {
	case "basic":
		username := getAuthValue(auth.Basic, "username")
		password := getAuthValue(auth.Basic, "password")
		sb.WriteString(fmt.Sprintf("\treq.SetBasicAuth(\"%s\", \"%s\")\n", username, password))
	case "bearer":
		token := getAuthValue(auth.Bearer, "token")
		sb.WriteString(fmt.Sprintf("\treq.Header.Set(\"Authorization\", \"Bearer %s\")\n", token))
	case "apikey":
		key := getAuthValue(auth.APIKey, "key")
		value := getAuthValue(auth.APIKey, "value")
		in := getAuthValue(auth.APIKey, "in")
		if in == "header" || in == "" {
			sb.WriteString(fmt.Sprintf("\treq.Header.Set(\"%s\", \"%s\")\n", key, value))
		}
	}
}

// getAuthValue extracts a value from auth key-value pairs
func getAuthValue(kvs []collections.KeyValue, key string) string {
	for _, kv := range kvs {
		if kv.Key == key {
			return kv.Value
		}
	}
	return ""
}
