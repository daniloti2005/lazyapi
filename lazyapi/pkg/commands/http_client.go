package commands

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lazyapi/lazyapi/pkg/auth"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/lazyapi/lazyapi/pkg/config"
)

// HTTPClient handles HTTP request execution
type HTTPClient struct {
	client     *http.Client
	config     *config.UserConfig
	authHelper *auth.Helper
}

// Response represents an HTTP response
type Response struct {
	StatusCode    int
	Status        string
	Headers       http.Header
	Body          []byte
	ContentType   string
	ResponseTime  time.Duration
	ContentLength int64
	Request       *http.Request
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(cfg *config.UserConfig) *HTTPClient {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
	}

	if cfg.Proxy.Enabled && cfg.Proxy.URL != "" {
		proxyURL, err := url.Parse(cfg.Proxy.URL)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &HTTPClient{
		client: &http.Client{
			Timeout:   time.Duration(cfg.DefaultTimeout) * time.Second,
			Transport: transport,
		},
		config:     cfg,
		authHelper: auth.NewHelper(),
	}
}

// Execute executes a request and returns the response
func (self *HTTPClient) Execute(req *collections.Request) (*Response, error) {
	httpReq, err := self.buildRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	// Apply default headers
	for key, value := range self.config.DefaultHeaders {
		if httpReq.Header.Get(key) == "" {
			httpReq.Header.Set(key, value)
		}
	}

	// Apply authentication
	if req.Auth != nil {
		if err := self.authHelper.Apply(httpReq, req.Auth); err != nil {
			return nil, fmt.Errorf("failed to apply auth: %w", err)
		}
	}

	start := time.Now()
	resp, err := self.client.Do(httpReq)
	elapsed := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return &Response{
		StatusCode:    resp.StatusCode,
		Status:        resp.Status,
		Headers:       resp.Header,
		Body:          body,
		ContentType:   resp.Header.Get("Content-Type"),
		ResponseTime:  elapsed,
		ContentLength: resp.ContentLength,
		Request:       httpReq,
	}, nil
}

func (self *HTTPClient) buildRequest(req *collections.Request) (*http.Request, error) {
	// Build URL
	rawURL := req.URL.Raw
	if rawURL == "" {
		rawURL = self.buildURL(req.URL)
	}

	// Build body
	var body io.Reader
	var contentType string

	if req.Body != nil {
		body, contentType = self.buildBody(req.Body)
	}

	// Create request
	httpReq, err := http.NewRequest(req.Method, rawURL, body)
	if err != nil {
		return nil, err
	}

	// Set headers
	for _, header := range req.Header {
		if !header.Disabled {
			httpReq.Header.Set(header.Key, header.Value)
		}
	}

	// Set content type if we have a body
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	return httpReq, nil
}

func (self *HTTPClient) buildURL(u *collections.URL) string {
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

func (self *HTTPClient) buildBody(body *collections.Body) (io.Reader, string) {
	switch body.Mode {
	case "raw":
		contentType := "text/plain"
		if body.Options != nil && body.Options.Raw.Language != "" {
			switch body.Options.Raw.Language {
			case "json":
				contentType = "application/json"
			case "xml":
				contentType = "application/xml"
			case "html":
				contentType = "text/html"
			case "javascript":
				contentType = "application/javascript"
			}
		}
		return strings.NewReader(body.Raw), contentType

	case "urlencoded":
		values := url.Values{}
		for _, kv := range body.URLEncoded {
			if !kv.Disabled {
				values.Add(kv.Key, kv.Value)
			}
		}
		return strings.NewReader(values.Encode()), "application/x-www-form-urlencoded"

	case "formdata":
		// For multipart form data, we'd need to use multipart.Writer
		// Simplified version here
		var buf bytes.Buffer
		for _, fd := range body.FormData {
			if !fd.Disabled && fd.Type == "text" {
				buf.WriteString(fmt.Sprintf("%s=%s&", fd.Key, fd.Value))
			}
		}
		return &buf, "multipart/form-data"

	default:
		return nil, ""
	}
}

// BodyAsString returns the response body as a string
func (self *Response) BodyAsString() string {
	return string(self.Body)
}

// BodyAsJSON returns the response body parsed as JSON
func (self *Response) BodyAsJSON() (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(self.Body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// BodyAsPrettyJSON returns the response body as formatted JSON
func (self *Response) BodyAsPrettyJSON() (string, error) {
	var data interface{}
	if err := json.Unmarshal(self.Body, &data); err != nil {
		return string(self.Body), nil // Return raw if not JSON
	}
	
	pretty, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return string(self.Body), nil
	}
	
	return string(pretty), nil
}

// IsSuccess returns true if the status code is 2xx
func (self *Response) IsSuccess() bool {
	return self.StatusCode >= 200 && self.StatusCode < 300
}

// IsRedirect returns true if the status code is 3xx
func (self *Response) IsRedirect() bool {
	return self.StatusCode >= 300 && self.StatusCode < 400
}

// IsClientError returns true if the status code is 4xx
func (self *Response) IsClientError() bool {
	return self.StatusCode >= 400 && self.StatusCode < 500
}

// IsServerError returns true if the status code is 5xx
func (self *Response) IsServerError() bool {
	return self.StatusCode >= 500 && self.StatusCode < 600
}
