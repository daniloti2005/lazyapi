package codegen

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// CurlGenerator generates curl commands from requests
type CurlGenerator struct{}

// NewCurlGenerator creates a new curl generator
func NewCurlGenerator() *CurlGenerator {
	return &CurlGenerator{}
}

// Generate generates a curl command from a request
func (self *CurlGenerator) Generate(req *collections.Request) string {
	var parts []string
	parts = append(parts, "curl")

	// Method
	if req.Method != "GET" {
		parts = append(parts, "-X", req.Method)
	}

	// URL
	rawURL := req.URL.Raw
	if rawURL == "" {
		rawURL = self.buildURL(req.URL)
	}
	parts = append(parts, fmt.Sprintf("'%s'", rawURL))

	// Headers
	for _, header := range req.Header {
		if !header.Disabled {
			parts = append(parts, "-H", fmt.Sprintf("'%s: %s'", header.Key, header.Value))
		}
	}

	// Auth
	if req.Auth != nil {
		authParts := self.generateAuth(req.Auth)
		parts = append(parts, authParts...)
	}

	// Body
	if req.Body != nil {
		bodyParts := self.generateBody(req.Body)
		parts = append(parts, bodyParts...)
	}

	return strings.Join(parts, " \\\n  ")
}

// GenerateOneLine generates a single-line curl command
func (self *CurlGenerator) GenerateOneLine(req *collections.Request) string {
	var parts []string
	parts = append(parts, "curl")

	if req.Method != "GET" {
		parts = append(parts, "-X", req.Method)
	}

	rawURL := req.URL.Raw
	if rawURL == "" {
		rawURL = self.buildURL(req.URL)
	}
	parts = append(parts, fmt.Sprintf("'%s'", rawURL))

	for _, header := range req.Header {
		if !header.Disabled {
			parts = append(parts, "-H", fmt.Sprintf("'%s: %s'", header.Key, header.Value))
		}
	}

	if req.Auth != nil {
		authParts := self.generateAuth(req.Auth)
		parts = append(parts, authParts...)
	}

	if req.Body != nil {
		bodyParts := self.generateBody(req.Body)
		parts = append(parts, bodyParts...)
	}

	return strings.Join(parts, " ")
}

func (self *CurlGenerator) buildURL(u *collections.URL) string {
	var sb strings.Builder

	if u.Protocol != "" {
		sb.WriteString(u.Protocol)
		sb.WriteString("://")
	} else {
		sb.WriteString("https://")
	}

	sb.WriteString(strings.Join(u.Host, "."))

	if len(u.Path) > 0 {
		sb.WriteString("/")
		sb.WriteString(strings.Join(u.Path, "/"))
	}

	if len(u.Query) > 0 {
		sb.WriteString("?")
		params := make([]string, 0, len(u.Query))
		for _, q := range u.Query {
			if !q.Disabled {
				params = append(params, fmt.Sprintf("%s=%s", url.QueryEscape(q.Key), url.QueryEscape(q.Value)))
			}
		}
		sb.WriteString(strings.Join(params, "&"))
	}

	return sb.String()
}

func (self *CurlGenerator) generateAuth(auth *collections.Auth) []string {
	var parts []string

	switch auth.Type {
	case "basic":
		username := self.getValue(auth.Basic, "username")
		password := self.getValue(auth.Basic, "password")
		parts = append(parts, "-u", fmt.Sprintf("'%s:%s'", username, password))

	case "bearer":
		token := self.getValue(auth.Bearer, "token")
		parts = append(parts, "-H", fmt.Sprintf("'Authorization: Bearer %s'", token))

	case "apikey":
		key := self.getValue(auth.APIKey, "key")
		value := self.getValue(auth.APIKey, "value")
		in := self.getValue(auth.APIKey, "in")
		if in == "header" || in == "" {
			parts = append(parts, "-H", fmt.Sprintf("'%s: %s'", key, value))
		}
		// Query params are handled in URL

	case "oauth2":
		accessToken := self.getValue(auth.OAuth2, "accessToken")
		tokenType := self.getValue(auth.OAuth2, "tokenType")
		if tokenType == "" {
			tokenType = "Bearer"
		}
		parts = append(parts, "-H", fmt.Sprintf("'Authorization: %s %s'", tokenType, accessToken))

	case "awsv4":
		// AWS signature is complex; suggest using --aws-sigv4 if available
		accessKey := self.getValue(auth.AWSv4, "accessKey")
		region := self.getValue(auth.AWSv4, "region")
		service := self.getValue(auth.AWSv4, "service")
		parts = append(parts, fmt.Sprintf("--aws-sigv4 'aws:amz:%s:%s'", region, service))
		parts = append(parts, "--user", fmt.Sprintf("'%s:$AWS_SECRET_KEY'", accessKey))
	}

	return parts
}

func (self *CurlGenerator) generateBody(body *collections.Body) []string {
	var parts []string

	switch body.Mode {
	case "raw":
		contentType := "text/plain"
		if body.Options != nil && body.Options.Raw.Language != "" {
			switch body.Options.Raw.Language {
			case "json":
				contentType = "application/json"
			case "xml":
				contentType = "application/xml"
			}
		}
		parts = append(parts, "-H", fmt.Sprintf("'Content-Type: %s'", contentType))
		
		// Escape single quotes in body
		escapedBody := strings.ReplaceAll(body.Raw, "'", "'\\''")
		parts = append(parts, "-d", fmt.Sprintf("'%s'", escapedBody))

	case "urlencoded":
		parts = append(parts, "-H", "'Content-Type: application/x-www-form-urlencoded'")
		var pairs []string
		for _, kv := range body.URLEncoded {
			if !kv.Disabled {
				pairs = append(pairs, fmt.Sprintf("%s=%s", url.QueryEscape(kv.Key), url.QueryEscape(kv.Value)))
			}
		}
		parts = append(parts, "-d", fmt.Sprintf("'%s'", strings.Join(pairs, "&")))

	case "formdata":
		for _, fd := range body.FormData {
			if !fd.Disabled {
				if fd.Type == "file" {
					parts = append(parts, "-F", fmt.Sprintf("'%s=@%s'", fd.Key, fd.Src))
				} else {
					parts = append(parts, "-F", fmt.Sprintf("'%s=%s'", fd.Key, fd.Value))
				}
			}
		}
	}

	return parts
}

func (self *CurlGenerator) getValue(params []collections.KeyValue, key string) string {
	for _, p := range params {
		if p.Key == key {
			return p.Value
		}
	}
	return ""
}

// ParseCurl parses a curl command into a Request
func ParseCurl(curlCmd string) (*collections.Request, error) {
	// Comprehensive curl parser handling common cases
	
	req := &collections.Request{
		Method: "GET",
		Header: []collections.Header{},
		URL:    &collections.URL{},
	}

	parts := tokenize(curlCmd)
	
	for i := 0; i < len(parts); i++ {
		part := parts[i]
		
		switch part {
		case "curl":
			continue
		case "-X", "--request":
			if i+1 < len(parts) {
				req.Method = strings.ToUpper(parts[i+1])
				i++
			}
		case "-H", "--header":
			if i+1 < len(parts) {
				header := parts[i+1]
				colonIdx := strings.Index(header, ":")
				if colonIdx > 0 {
					key := strings.TrimSpace(header[:colonIdx])
					value := strings.TrimSpace(header[colonIdx+1:])
					
					// Check for Authorization header to extract auth info
					if strings.EqualFold(key, "Authorization") {
						if strings.HasPrefix(value, "Bearer ") {
							req.Auth = &collections.Auth{
								Type: "bearer",
								Bearer: []collections.KeyValue{
									{Key: "token", Value: strings.TrimPrefix(value, "Bearer ")},
								},
							}
							// Still add header for reference
						} else if strings.HasPrefix(value, "Basic ") {
							// Decode basic auth
							req.Auth = &collections.Auth{
								Type: "basic",
								Basic: []collections.KeyValue{
									{Key: "encoded", Value: strings.TrimPrefix(value, "Basic ")},
								},
							}
						}
					}
					
					req.Header = append(req.Header, collections.Header{
						Key:   key,
						Value: value,
					})
				}
				i++
			}
		case "-d", "--data", "--data-raw", "--data-binary":
			if i+1 < len(parts) {
				data := parts[i+1]
				
				// Detect if JSON
				mode := "raw"
				lang := "text"
				if strings.HasPrefix(strings.TrimSpace(data), "{") || strings.HasPrefix(strings.TrimSpace(data), "[") {
					lang = "json"
				}
				
				req.Body = &collections.Body{
					Mode: mode,
					Raw:  data,
					Options: &collections.BodyOptions{
						Raw: collections.RawOptions{Language: lang},
					},
				}
				if req.Method == "GET" {
					req.Method = "POST"
				}
				i++
			}
		case "--data-urlencode":
			if i+1 < len(parts) {
				data := parts[i+1]
				if req.Body == nil {
					req.Body = &collections.Body{
						Mode:       "urlencoded",
						URLEncoded: []collections.KeyValue{},
					}
				}
				// Parse key=value
				eqIdx := strings.Index(data, "=")
				if eqIdx > 0 {
					req.Body.URLEncoded = append(req.Body.URLEncoded, collections.KeyValue{
						Key:   data[:eqIdx],
						Value: data[eqIdx+1:],
					})
				}
				if req.Method == "GET" {
					req.Method = "POST"
				}
				i++
			}
		case "-F", "--form":
			if i+1 < len(parts) {
				data := parts[i+1]
				if req.Body == nil {
					req.Body = &collections.Body{
						Mode:     "formdata",
						FormData: []collections.FormData{},
					}
				}
				// Parse key=value or key=@file
				eqIdx := strings.Index(data, "=")
				if eqIdx > 0 {
					key := data[:eqIdx]
					value := data[eqIdx+1:]
					fd := collections.FormData{Key: key}
					if strings.HasPrefix(value, "@") {
						fd.Type = "file"
						fd.Src = strings.TrimPrefix(value, "@")
					} else {
						fd.Type = "text"
						fd.Value = value
					}
					req.Body.FormData = append(req.Body.FormData, fd)
				}
				if req.Method == "GET" {
					req.Method = "POST"
				}
				i++
			}
		case "-u", "--user":
			if i+1 < len(parts) {
				creds := parts[i+1]
				colonIdx := strings.Index(creds, ":")
				if colonIdx > 0 {
					req.Auth = &collections.Auth{
						Type: "basic",
						Basic: []collections.KeyValue{
							{Key: "username", Value: creds[:colonIdx]},
							{Key: "password", Value: creds[colonIdx+1:]},
						},
					}
				}
				i++
			}
		case "-k", "--insecure":
			// Mark as insecure (could be stored in request options)
			continue
		case "-L", "--location":
			// Follow redirects (default behavior)
			continue
		case "-v", "--verbose", "-s", "--silent", "-S", "--show-error":
			// Display options - ignore
			continue
		case "-o", "--output", "-O", "--remote-name":
			// Output options - skip next arg
			if i+1 < len(parts) {
				i++
			}
		case "--compressed":
			// Accept encoding header
			req.Header = append(req.Header, collections.Header{
				Key:   "Accept-Encoding",
				Value: "gzip, deflate, br",
			})
		case "-A", "--user-agent":
			if i+1 < len(parts) {
				req.Header = append(req.Header, collections.Header{
					Key:   "User-Agent",
					Value: parts[i+1],
				})
				i++
			}
		case "-e", "--referer":
			if i+1 < len(parts) {
				req.Header = append(req.Header, collections.Header{
					Key:   "Referer",
					Value: parts[i+1],
				})
				i++
			}
		case "-b", "--cookie":
			if i+1 < len(parts) {
				req.Header = append(req.Header, collections.Header{
					Key:   "Cookie",
					Value: parts[i+1],
				})
				i++
			}
		default:
			// Assume it's the URL if it looks like one
			if strings.HasPrefix(part, "http://") || strings.HasPrefix(part, "https://") {
				req.URL.Raw = part
				// Parse URL to extract components
				if parsedURL, err := url.Parse(part); err == nil {
					req.URL.Protocol = parsedURL.Scheme
					req.URL.Host = strings.Split(parsedURL.Host, ".")
					if parsedURL.Path != "" {
						req.URL.Path = strings.Split(strings.TrimPrefix(parsedURL.Path, "/"), "/")
					}
					// Parse query params
					for key, values := range parsedURL.Query() {
						for _, v := range values {
							req.URL.Query = append(req.URL.Query, collections.KeyValue{
								Key:   key,
								Value: v,
							})
						}
					}
				}
			}
		}
	}

	// Validate URL was found
	if req.URL.Raw == "" {
		return nil, fmt.Errorf("no URL found in curl command")
	}

	return req, nil
}

// tokenize splits a curl command into tokens, respecting quotes
func tokenize(cmd string) []string {
	var tokens []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)

	for _, r := range cmd {
		switch {
		case r == '\'' || r == '"':
			if !inQuote {
				inQuote = true
				quoteChar = r
			} else if r == quoteChar {
				inQuote = false
				quoteChar = 0
			} else {
				current.WriteRune(r)
			}
		case r == ' ' || r == '\t' || r == '\n':
			if inQuote {
				current.WriteRune(r)
			} else if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		case r == '\\':
			// Skip backslash for line continuation
			continue
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

// SortedHeaderKeys returns header keys sorted alphabetically
func SortedHeaderKeys(headers []collections.Header) []string {
	keys := make([]string, len(headers))
	for i, h := range headers {
		keys[i] = h.Key
	}
	sort.Strings(keys)
	return keys
}
