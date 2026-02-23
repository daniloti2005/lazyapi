package app

import (
	"os"
	"path/filepath"

	"github.com/lazyapi/lazyapi/pkg/config"
)

// AppConfig holds the application configuration
type AppConfig struct {
	Name      string
	Version   string
	BuildDate string
	UserConfig *config.UserConfig
	ConfigDir  string
	Debug      bool
}

// NewAppConfig creates a new application configuration
func NewAppConfig(name, version, buildDate string) (*AppConfig, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return nil, err
	}

	userConfig, err := config.LoadUserConfig(configDir)
	if err != nil {
		return nil, err
	}

	return &AppConfig{
		Name:       name,
		Version:    version,
		BuildDate:  buildDate,
		UserConfig: userConfig,
		ConfigDir:  configDir,
		Debug:      os.Getenv("DEBUG") == "1",
	}, nil
}

func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config", "lazyapi")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return configDir, nil
}
