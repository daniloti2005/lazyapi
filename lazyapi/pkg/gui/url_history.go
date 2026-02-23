package gui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// URLHistory manages URL history for autocomplete
type URLHistory struct {
	URLs    []string `json:"urls"`
	MaxSize int      `json:"-"`
	path    string
}

// NewURLHistory creates a new URL history manager
func NewURLHistory(configDir string) *URLHistory {
	h := &URLHistory{
		URLs:    []string{},
		MaxSize: 100,
		path:    filepath.Join(configDir, "url_history.json"),
	}
	h.Load()
	return h
}

// Add adds a URL to history
func (self *URLHistory) Add(url string) {
	if url == "" {
		return
	}

	// Remove if already exists
	for i, u := range self.URLs {
		if u == url {
			self.URLs = append(self.URLs[:i], self.URLs[i+1:]...)
			break
		}
	}

	// Add to front
	self.URLs = append([]string{url}, self.URLs...)

	// Trim to max size
	if len(self.URLs) > self.MaxSize {
		self.URLs = self.URLs[:self.MaxSize]
	}

	self.Save()
}

// GetSuggestions returns URLs matching the prefix
func (self *URLHistory) GetSuggestions(prefix string) []string {
	if prefix == "" {
		return self.URLs
	}

	prefix = strings.ToLower(prefix)
	var suggestions []string
	for _, url := range self.URLs {
		if strings.Contains(strings.ToLower(url), prefix) {
			suggestions = append(suggestions, url)
		}
	}
	return suggestions
}

// Load loads history from disk
func (self *URLHistory) Load() error {
	data, err := os.ReadFile(self.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, self)
}

// Save saves history to disk
func (self *URLHistory) Save() error {
	data, err := json.MarshalIndent(self, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(self.path, data, 0644)
}
