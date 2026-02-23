package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// Helper handles authentication for HTTP requests
type Helper struct{}

// NewHelper creates a new auth helper
func NewHelper() *Helper {
	return &Helper{}
}

// Apply applies authentication to an HTTP request
func (self *Helper) Apply(req *http.Request, auth *collections.Auth) error {
	switch auth.Type {
	case "basic":
		return self.applyBasic(req, auth.Basic)
	case "bearer":
		return self.applyBearer(req, auth.Bearer)
	case "apikey":
		return self.applyAPIKey(req, auth.APIKey)
	case "oauth2":
		return self.applyOAuth2(req, auth.OAuth2)
	case "awsv4":
		return self.applyAWSv4(req, auth.AWSv4)
	case "noauth", "":
		return nil
	default:
		return fmt.Errorf("unsupported auth type: %s", auth.Type)
	}
}

func (self *Helper) applyBasic(req *http.Request, params []collections.KeyValue) error {
	username := self.getValue(params, "username")
	password := self.getValue(params, "password")

	if username == "" {
		return fmt.Errorf("basic auth requires username")
	}

	credentials := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	req.Header.Set("Authorization", "Basic "+credentials)
	return nil
}

func (self *Helper) applyBearer(req *http.Request, params []collections.KeyValue) error {
	token := self.getValue(params, "token")

	if token == "" {
		return fmt.Errorf("bearer auth requires token")
	}

	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func (self *Helper) applyAPIKey(req *http.Request, params []collections.KeyValue) error {
	key := self.getValue(params, "key")
	value := self.getValue(params, "value")
	in := self.getValue(params, "in") // header or query

	if key == "" || value == "" {
		return fmt.Errorf("api key auth requires key and value")
	}

	switch in {
	case "query":
		q := req.URL.Query()
		q.Add(key, value)
		req.URL.RawQuery = q.Encode()
	case "header", "":
		req.Header.Set(key, value)
	default:
		return fmt.Errorf("invalid api key location: %s", in)
	}

	return nil
}

func (self *Helper) applyOAuth2(req *http.Request, params []collections.KeyValue) error {
	accessToken := self.getValue(params, "accessToken")
	tokenType := self.getValue(params, "tokenType")
	headerPrefix := self.getValue(params, "headerPrefix")
	addTokenTo := self.getValue(params, "addTokenTo") // header or queryParams

	if accessToken == "" {
		return fmt.Errorf("oauth2 requires accessToken")
	}

	if tokenType == "" {
		tokenType = "Bearer"
	}

	if headerPrefix == "" {
		headerPrefix = tokenType
	}

	switch addTokenTo {
	case "queryParams":
		q := req.URL.Query()
		q.Add("access_token", accessToken)
		req.URL.RawQuery = q.Encode()
	case "header", "":
		req.Header.Set("Authorization", headerPrefix+" "+accessToken)
	}

	return nil
}

func (self *Helper) applyAWSv4(req *http.Request, params []collections.KeyValue) error {
	accessKey := self.getValue(params, "accessKey")
	secretKey := self.getValue(params, "secretKey")
	region := self.getValue(params, "region")
	service := self.getValue(params, "service")
	sessionToken := self.getValue(params, "sessionToken")

	if accessKey == "" || secretKey == "" {
		return fmt.Errorf("aws signature requires accessKey and secretKey")
	}

	if region == "" {
		region = "us-east-1"
	}

	if service == "" {
		service = "execute-api"
	}

	// AWS Signature V4 implementation
	t := time.Now().UTC()
	amzDate := t.Format("20060102T150405Z")
	dateStamp := t.Format("20060102")

	// Set required headers
	req.Header.Set("X-Amz-Date", amzDate)
	if sessionToken != "" {
		req.Header.Set("X-Amz-Security-Token", sessionToken)
	}

	// Create canonical request
	canonicalURI := req.URL.Path
	if canonicalURI == "" {
		canonicalURI = "/"
	}

	canonicalQueryString := self.getCanonicalQueryString(req.URL)
	signedHeaders, canonicalHeaders := self.getCanonicalHeaders(req)

	payloadHash := self.hashPayload(req)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		canonicalQueryString,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	// Create string to sign
	algorithm := "AWS4-HMAC-SHA256"
	credentialScope := dateStamp + "/" + region + "/" + service + "/aws4_request"
	stringToSign := strings.Join([]string{
		algorithm,
		amzDate,
		credentialScope,
		self.sha256Hash(canonicalRequest),
	}, "\n")

	// Calculate signature
	signingKey := self.getSignatureKey(secretKey, dateStamp, region, service)
	signature := hex.EncodeToString(self.hmacSHA256(signingKey, []byte(stringToSign)))

	// Create authorization header
	authHeader := fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm, accessKey, credentialScope, signedHeaders, signature)

	req.Header.Set("Authorization", authHeader)
	return nil
}

func (self *Helper) getValue(params []collections.KeyValue, key string) string {
	for _, p := range params {
		if p.Key == key {
			return p.Value
		}
	}
	return ""
}

func (self *Helper) getCanonicalQueryString(u *url.URL) string {
	params := u.Query()
	if len(params) == 0 {
		return ""
	}

	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var pairs []string
	for _, k := range keys {
		for _, v := range params[k] {
			pairs = append(pairs, url.QueryEscape(k)+"="+url.QueryEscape(v))
		}
	}

	return strings.Join(pairs, "&")
}

func (self *Helper) getCanonicalHeaders(req *http.Request) (signedHeaders, canonicalHeaders string) {
	headers := make(map[string]string)
	var headerNames []string

	// Include host
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	headers["host"] = host
	headerNames = append(headerNames, "host")

	// Include x-amz-* headers
	for name, values := range req.Header {
		lowerName := strings.ToLower(name)
		if strings.HasPrefix(lowerName, "x-amz-") {
			headers[lowerName] = strings.TrimSpace(values[0])
			headerNames = append(headerNames, lowerName)
		}
	}

	sort.Strings(headerNames)

	var canonicalParts []string
	for _, name := range headerNames {
		canonicalParts = append(canonicalParts, name+":"+headers[name])
	}

	canonicalHeaders = strings.Join(canonicalParts, "\n") + "\n"
	signedHeaders = strings.Join(headerNames, ";")

	return signedHeaders, canonicalHeaders
}

func (self *Helper) hashPayload(req *http.Request) string {
	// For requests without body
	if req.Body == nil || req.ContentLength == 0 {
		return self.sha256Hash("")
	}

	// For simplicity, use unsigned payload for now
	return "UNSIGNED-PAYLOAD"
}

func (self *Helper) sha256Hash(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (self *Helper) hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func (self *Helper) getSignatureKey(secretKey, dateStamp, region, service string) []byte {
	kDate := self.hmacSHA256([]byte("AWS4"+secretKey), []byte(dateStamp))
	kRegion := self.hmacSHA256(kDate, []byte(region))
	kService := self.hmacSHA256(kRegion, []byte(service))
	kSigning := self.hmacSHA256(kService, []byte("aws4_request"))
	return kSigning
}
