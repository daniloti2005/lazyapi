package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// UserConfig holds user-specific configuration
type UserConfig struct {
	// GUI settings
	Gui GuiConfig `yaml:"gui"`

	// Default timeout for requests in seconds
	DefaultTimeout int `yaml:"defaultTimeout"`

	// Default headers to add to all requests
	DefaultHeaders map[string]string `yaml:"defaultHeaders"`

	// Proxy settings
	Proxy ProxyConfig `yaml:"proxy"`

	// Theme settings
	Theme ThemeConfig `yaml:"theme"`
}

// GuiConfig holds GUI-specific settings
type GuiConfig struct {
	// Show line numbers in response body
	ShowLineNumbers bool `yaml:"showLineNumbers"`

	// Word wrap in response body
	WordWrap bool `yaml:"wordWrap"`

	// Side panel width percentage
	SidePanelWidth float64 `yaml:"sidePanelWidth"`

	// Show response time
	ShowResponseTime bool `yaml:"showResponseTime"`

	// Language
	Language string `yaml:"language"`
}

// ProxyConfig holds proxy settings
type ProxyConfig struct {
	Enabled  bool   `yaml:"enabled"`
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// ThemeConfig holds theme settings
type ThemeConfig struct {
	// Color scheme: "dark", "light", "auto"
	ColorScheme string `yaml:"colorScheme"`

	// Method colors
	MethodColors MethodColors `yaml:"methodColors"`

	// Status code colors
	StatusColors StatusColors `yaml:"statusColors"`
}

// MethodColors defines colors for HTTP methods
type MethodColors struct {
	GET    string `yaml:"get"`
	POST   string `yaml:"post"`
	PUT    string `yaml:"put"`
	PATCH  string `yaml:"patch"`
	DELETE string `yaml:"delete"`
}

// StatusColors defines colors for status code ranges
type StatusColors struct {
	Success     string `yaml:"success"`     // 2xx
	Redirect    string `yaml:"redirect"`    // 3xx
	ClientError string `yaml:"clientError"` // 4xx
	ServerError string `yaml:"serverError"` // 5xx
}

// DefaultConfig returns the default configuration
func DefaultConfig() *UserConfig {
	return &UserConfig{
		DefaultTimeout: 30,
		DefaultHeaders: map[string]string{
			"User-Agent": "LazyAPI/1.0",
		},
		Gui: GuiConfig{
			ShowLineNumbers:  true,
			WordWrap:         false,
			SidePanelWidth:   0.3,
			ShowResponseTime: true,
			Language:         "en",
		},
		Proxy: ProxyConfig{
			Enabled: false,
		},
		Theme: ThemeConfig{
			ColorScheme: "dark",
			MethodColors: MethodColors{
				GET:    "green",
				POST:   "yellow",
				PUT:    "blue",
				PATCH:  "cyan",
				DELETE: "red",
			},
			StatusColors: StatusColors{
				Success:     "green",
				Redirect:    "cyan",
				ClientError: "yellow",
				ServerError: "red",
			},
		},
	}
}

// LoadUserConfig loads the user configuration from disk
func LoadUserConfig(configDir string) (*UserConfig, error) {
	configPath := filepath.Join(configDir, "config.yaml")

	config := DefaultConfig()

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Create default config file
			if err := SaveUserConfig(configDir, config); err != nil {
				return nil, err
			}
			return config, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

// SaveUserConfig saves the user configuration to disk
func SaveUserConfig(configDir string, config *UserConfig) error {
	configPath := filepath.Join(configDir, "config.yaml")

	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
