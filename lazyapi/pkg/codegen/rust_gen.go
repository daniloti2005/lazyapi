package codegen

import (
	"fmt"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// RustGenerator generates Rust code using reqwest library
type RustGenerator struct{}

// Language returns the language
func (self *RustGenerator) Language() Language {
	return LangRust
}

// Generate generates Rust code from a request
func (self *RustGenerator) Generate(req *collections.Request) string {
	var sb strings.Builder

	// Dependencies comment
	sb.WriteString("// Add to Cargo.toml:\n")
	sb.WriteString("// [dependencies]\n")
	sb.WriteString("// reqwest = { version = \"0.11\", features = [\"blocking\"] }\n")
	sb.WriteString("// tokio = { version = \"1\", features = [\"full\"] }\n\n")

	sb.WriteString("use reqwest;\n\n")

	sb.WriteString("#[tokio::main]\n")
	sb.WriteString("async fn main() -> Result<(), Box<dyn std::error::Error>> {\n")

	// URL
	url := req.URL.Raw
	if url == "" {
		url = "https://api.example.com"
	}
	sb.WriteString(fmt.Sprintf("    let url = \"%s\";\n\n", url))

	// Client
	sb.WriteString("    let client = reqwest::Client::new();\n\n")

	// Build request
	method := strings.ToLower(req.Method)
	sb.WriteString(fmt.Sprintf("    let response = client.%s(url)\n", method))

	// Headers
	for _, header := range req.Header {
		if !header.Disabled {
			sb.WriteString(fmt.Sprintf("        .header(\"%s\", \"%s\")\n", header.Key, header.Value))
		}
	}

	// Auth
	if req.Auth != nil {
		switch req.Auth.Type {
		case "bearer":
			token := getAuthValue(req.Auth.Bearer, "token")
			sb.WriteString(fmt.Sprintf("        .bearer_auth(\"%s\")\n", token))
		case "basic":
			username := getAuthValue(req.Auth.Basic, "username")
			password := getAuthValue(req.Auth.Basic, "password")
			sb.WriteString(fmt.Sprintf("        .basic_auth(\"%s\", Some(\"%s\"))\n", username, password))
		case "apikey":
			key := getAuthValue(req.Auth.APIKey, "key")
			value := getAuthValue(req.Auth.APIKey, "value")
			in := getAuthValue(req.Auth.APIKey, "in")
			if in == "header" || in == "" {
				sb.WriteString(fmt.Sprintf("        .header(\"%s\", \"%s\")\n", key, value))
			}
		}
	}

	// Body
	if req.Body != nil && req.Body.Raw != "" {
		sb.WriteString(fmt.Sprintf("        .body(r#\"%s\"#)\n", req.Body.Raw))
	}

	sb.WriteString("        .send()\n")
	sb.WriteString("        .await?;\n\n")

	// Response
	sb.WriteString("    println!(\"Status: {}\", response.status());\n")
	sb.WriteString("    let body = response.text().await?;\n")
	sb.WriteString("    println!(\"Body: {}\", body);\n\n")

	sb.WriteString("    Ok(())\n")
	sb.WriteString("}\n")

	return sb.String()
}
