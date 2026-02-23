package collections

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Collection represents a Postman Collection v2.1
type Collection struct {
	Info     CollectionInfo `json:"info"`
	Items    []Item         `json:"item"`
	Variable []Variable     `json:"variable,omitempty"` // Collection-level variables (Postman compatible)
	FilePath string         `json:"-"`                  // Path to source file (not serialized)
	Modified bool           `json:"-"`                  // Has unsaved changes (not serialized)
}

// Variable represents a collection variable (Postman compatible)
type Variable struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Enabled bool   `json:"enabled,omitempty"`
}

// CollectionInfo holds collection metadata
type CollectionInfo struct {
	PostmanID   string `json:"_postman_id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Schema      string `json:"schema"`
}

// Item represents an item in the collection (can be folder or request)
type Item struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Items       []Item    `json:"item,omitempty"`  // For folders
	Request     *Request  `json:"request,omitempty"` // For requests
	Response    []Response `json:"response,omitempty"`
}

// Request represents an HTTP request
type Request struct {
	Method      string       `json:"method"`
	Header      []Header     `json:"header,omitempty"`
	Body        *Body        `json:"body,omitempty"`
	URL         *URL         `json:"url"`
	Auth        *Auth        `json:"auth,omitempty"`
	Description string       `json:"description,omitempty"`
}

// Header represents an HTTP header
type Header struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
}

// Body represents the request body
type Body struct {
	Mode       string      `json:"mode"` // raw, urlencoded, formdata, file, graphql
	Raw        string      `json:"raw,omitempty"`
	URLEncoded []KeyValue  `json:"urlencoded,omitempty"`
	FormData   []FormData  `json:"formdata,omitempty"`
	Options    *BodyOptions `json:"options,omitempty"`
}

// BodyOptions holds body-specific options
type BodyOptions struct {
	Raw RawOptions `json:"raw,omitempty"`
}

// RawOptions holds raw body options
type RawOptions struct {
	Language string `json:"language"` // json, xml, text, javascript, html
}

// KeyValue represents a key-value pair
type KeyValue struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
}

// FormData represents form data
type FormData struct {
	Key         string `json:"key"`
	Value       string `json:"value,omitempty"`
	Type        string `json:"type"` // text, file
	Src         string `json:"src,omitempty"` // For file type
	Description string `json:"description,omitempty"`
	Disabled    bool   `json:"disabled,omitempty"`
}

// URL represents a request URL
type URL struct {
	Raw      string     `json:"raw"`
	Protocol string     `json:"protocol,omitempty"`
	Host     []string   `json:"host,omitempty"`
	Path     []string   `json:"path,omitempty"`
	Query    []KeyValue `json:"query,omitempty"`
	Variable []KeyValue `json:"variable,omitempty"`
}

// Auth represents authentication configuration
type Auth struct {
	Type   string     `json:"type"` // noauth, basic, bearer, apikey, oauth2, awsv4
	Basic  []KeyValue `json:"basic,omitempty"`
	Bearer []KeyValue `json:"bearer,omitempty"`
	APIKey []KeyValue `json:"apikey,omitempty"`
	OAuth2 []KeyValue `json:"oauth2,omitempty"`
	AWSv4  []KeyValue `json:"awsv4,omitempty"`
}

// Response represents a saved response
type Response struct {
	Name            string   `json:"name"`
	OriginalRequest *Request `json:"originalRequest,omitempty"`
	Status          string   `json:"status,omitempty"`
	Code            int      `json:"code,omitempty"`
	Header          []Header `json:"header,omitempty"`
	Body            string   `json:"body,omitempty"`
	ResponseTime    int      `json:"responseTime,omitempty"`
}

// PostmanSchemaV21 is the schema URL for Postman Collection v2.1
const PostmanSchemaV21 = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// NewCollection creates a new empty collection
func NewCollection(name string) *Collection {
	return &Collection{
		Info: CollectionInfo{
			Name:   name,
			Schema: PostmanSchemaV21,
		},
		Items: []Item{},
	}
}

// AddRequest adds a request to the collection
func (self *Collection) AddRequest(name string, req *Request) {
	self.Items = append(self.Items, Item{
		Name:    name,
		Request: req,
	})
}

// AddFolder adds a folder to the collection
func (self *Collection) AddFolder(name string) *Item {
	folder := Item{
		Name:  name,
		Items: []Item{},
	}
	self.Items = append(self.Items, folder)
	return &self.Items[len(self.Items)-1]
}

// RemoveRequest removes a request by index
func (self *Collection) RemoveRequest(index int) error {
	if index < 0 || index >= len(self.Items) {
		return nil
	}
	self.Items = append(self.Items[:index], self.Items[index+1:]...)
	return nil
}

// Manager handles collection operations
type Manager struct {
	ConfigDir    string
	Collections  []*Collection
	ActiveIndex  int
}

// NewManager creates a new collection manager
func NewManager(configDir string) (*Manager, error) {
	collectionsDir := filepath.Join(configDir, "collections")
	if err := os.MkdirAll(collectionsDir, 0755); err != nil {
		return nil, err
	}

	manager := &Manager{
		ConfigDir:   configDir,
		Collections: []*Collection{},
		ActiveIndex: -1,
	}

	// Load existing collections
	if err := manager.LoadAll(); err != nil {
		return nil, err
	}

	return manager, nil
}

// LoadAll loads all collections from the config directory
func (self *Manager) LoadAll() error {
	collectionsDir := filepath.Join(self.ConfigDir, "collections")

	entries, err := os.ReadDir(collectionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".json" {
			collection, err := self.LoadCollection(filepath.Join(collectionsDir, entry.Name()))
			if err != nil {
				continue // Skip invalid collections
			}
			self.Collections = append(self.Collections, collection)
		}
	}

	if len(self.Collections) > 0 {
		self.ActiveIndex = 0
	}

	return nil
}

// LoadCollection loads a collection from a file
func (self *Manager) LoadCollection(path string) (*Collection, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var collection Collection
	if err := json.Unmarshal(data, &collection); err != nil {
		return nil, err
	}

	// Store the source file path
	collection.FilePath = path
	collection.Modified = false

	return &collection, nil
}

// SaveCollection saves a collection to disk
func (self *Manager) SaveCollection(collection *Collection) error {
	collectionsDir := filepath.Join(self.ConfigDir, "collections")

	filename := sanitizeFilename(collection.Info.Name) + ".json"
	path := filepath.Join(collectionsDir, filename)

	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// ImportPostmanCollection imports a Postman collection from a file
func (self *Manager) ImportPostmanCollection(path string) (*Collection, error) {
	collection, err := self.LoadCollection(path)
	if err != nil {
		return nil, err
	}

	self.Collections = append(self.Collections, collection)
	
	if err := self.SaveCollection(collection); err != nil {
		return nil, err
	}

	return collection, nil
}

// ExportCollection exports a collection to a file
func (self *Manager) ExportCollection(collection *Collection, path string) error {
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// SaveCollectionAs saves a collection to a specific path
func (self *Manager) SaveCollectionAs(collection *Collection, path string) error {
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	collection.FilePath = path
	collection.Modified = false
	return nil
}

// SaveCollectionToFile saves a collection to its source file (or config dir if no source)
func (self *Manager) SaveCollectionToFile(collection *Collection) error {
	if collection.FilePath != "" {
		return self.SaveCollectionAs(collection, collection.FilePath)
	}
	// Fallback to saving in config directory
	return self.SaveCollection(collection)
}

// OpenCollectionFile opens a collection from any path and adds it to the manager
func (self *Manager) OpenCollectionFile(path string) (*Collection, error) {
	collection, err := self.LoadCollection(path)
	if err != nil {
		return nil, err
	}

	self.Collections = append(self.Collections, collection)
	self.ActiveIndex = len(self.Collections) - 1
	return collection, nil
}

// CloseCollection removes a collection from the manager (does not delete file)
func (self *Manager) CloseCollection(index int) error {
	if index < 0 || index >= len(self.Collections) {
		return nil
	}

	// Remove from slice (but don't delete file)
	self.Collections = append(self.Collections[:index], self.Collections[index+1:]...)

	// Update active index
	if len(self.Collections) == 0 {
		self.ActiveIndex = -1
	} else if self.ActiveIndex >= len(self.Collections) {
		self.ActiveIndex = len(self.Collections) - 1
	}

	return nil
}

// GetActiveCollection returns the currently active collection
func (self *Manager) GetActiveCollection() *Collection {
	if self.ActiveIndex >= 0 && self.ActiveIndex < len(self.Collections) {
		return self.Collections[self.ActiveIndex]
	}
	return nil
}

// CreateCollection creates a new collection
func (self *Manager) CreateCollection(name string) *Collection {
	collection := NewCollection(name)
	self.Collections = append(self.Collections, collection)
	self.ActiveIndex = len(self.Collections) - 1
	return collection
}

// DeleteCollection removes a collection by index
func (self *Manager) DeleteCollection(index int) error {
	if index < 0 || index >= len(self.Collections) {
		return nil
	}

	// Remove file
	collection := self.Collections[index]
	collectionsDir := filepath.Join(self.ConfigDir, "collections")
	filename := sanitizeFilename(collection.Info.Name) + ".json"
	path := filepath.Join(collectionsDir, filename)
	os.Remove(path) // Ignore error if file doesn't exist

	// Remove from slice
	self.Collections = append(self.Collections[:index], self.Collections[index+1:]...)

	// Update active index
	if len(self.Collections) == 0 {
		self.ActiveIndex = -1
	} else if self.ActiveIndex >= len(self.Collections) {
		self.ActiveIndex = len(self.Collections) - 1
	}

	return nil
}

// GetAllRequests returns all requests from the active collection (flattened)
func (self *Manager) GetAllRequests() []*RequestRef {
	collection := self.GetActiveCollection()
	if collection == nil {
		return nil
	}

	var requests []*RequestRef
	self.collectRequests(collection.Items, "", &requests)
	return requests
}

// RequestRef is a reference to a request with its path
type RequestRef struct {
	Path    string
	Name    string
	Request *Request
	Item    *Item
}

func (self *Manager) collectRequests(items []Item, path string, refs *[]*RequestRef) {
	for i := range items {
		item := &items[i]
		itemPath := item.Name
		if path != "" {
			itemPath = path + "/" + item.Name
		}

		if item.Request != nil {
			*refs = append(*refs, &RequestRef{
				Path:    itemPath,
				Name:    item.Name,
				Request: item.Request,
				Item:    item,
			})
		}

		if len(item.Items) > 0 {
			self.collectRequests(item.Items, itemPath, refs)
		}
	}
}

func sanitizeFilename(name string) string {
	// Simple sanitization - replace problematic characters
	result := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			result += string(r)
		} else if r == ' ' {
			result += "_"
		}
	}
	if result == "" {
		result = "collection_" + time.Now().Format("20060102150405")
	}
	return result
}
