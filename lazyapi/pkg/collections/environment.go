package collections

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Environment represents a named environment with variables
type Environment struct {
	Name   string     `json:"name"`
	Values []Variable `json:"values"`
}

// EnvironmentConfig holds all environments for a collection
type EnvironmentConfig struct {
	Environments []Environment `json:"environments"`
	Globals      []Variable    `json:"globals"`
	Active       string        `json:"active"`
}

// EnvironmentManager handles environment operations for collections
type EnvironmentManager struct {
	configDir string
	configs   map[string]*EnvironmentConfig // key: collection name
}

// NewEnvironmentManager creates a new environment manager
func NewEnvironmentManager(configDir string) *EnvironmentManager {
	envDir := filepath.Join(configDir, "environments")
	os.MkdirAll(envDir, 0755)

	return &EnvironmentManager{
		configDir: envDir,
		configs:   make(map[string]*EnvironmentConfig),
	}
}

// GetConfig returns the environment config for a collection, creating default if needed
func (self *EnvironmentManager) GetConfig(collectionName string) *EnvironmentConfig {
	if cfg, ok := self.configs[collectionName]; ok {
		return cfg
	}

	// Try to load from file
	cfg := self.loadConfig(collectionName)
	if cfg == nil {
		// Create default config
		cfg = &EnvironmentConfig{
			Environments: []Environment{
				{Name: "default", Values: []Variable{}},
			},
			Globals: []Variable{},
			Active:  "default",
		}
	}

	self.configs[collectionName] = cfg
	return cfg
}

// SaveConfig saves the environment config for a collection
func (self *EnvironmentManager) SaveConfig(collectionName string) error {
	cfg, ok := self.configs[collectionName]
	if !ok {
		return nil
	}

	filename := self.getConfigPath(collectionName)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// loadConfig loads environment config from file
func (self *EnvironmentManager) loadConfig(collectionName string) *EnvironmentConfig {
	filename := self.getConfigPath(collectionName)
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil
	}

	var cfg EnvironmentConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil
	}

	return &cfg
}

// getConfigPath returns the path to the environment config file
func (self *EnvironmentManager) getConfigPath(collectionName string) string {
	safeName := sanitizeName(collectionName)
	return filepath.Join(self.configDir, safeName+".json")
}

// sanitizeName creates a safe filename
func sanitizeName(name string) string {
	result := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			result += string(r)
		} else if r == ' ' {
			result += "_"
		}
	}
	if result == "" {
		result = "default"
	}
	return strings.ToLower(result)
}

// GetActiveEnvironment returns the active environment for a collection
func (self *EnvironmentManager) GetActiveEnvironment(collectionName string) *Environment {
	cfg := self.GetConfig(collectionName)
	for i := range cfg.Environments {
		if cfg.Environments[i].Name == cfg.Active {
			return &cfg.Environments[i]
		}
	}
	if len(cfg.Environments) > 0 {
		return &cfg.Environments[0]
	}
	return nil
}

// SetActiveEnvironment sets the active environment
func (self *EnvironmentManager) SetActiveEnvironment(collectionName, envName string) bool {
	cfg := self.GetConfig(collectionName)
	for _, env := range cfg.Environments {
		if env.Name == envName {
			cfg.Active = envName
			return true
		}
	}
	return false
}

// GetAllVariables returns merged variables (collection vars + globals + env vars)
// Priority: env vars > globals > collection vars
func (self *EnvironmentManager) GetAllVariables(collection *Collection) map[string]string {
	result := make(map[string]string)

	// First add collection-level variables
	for _, v := range collection.Variable {
		if v.Enabled || v.Enabled == false && v.Type == "" { // default enabled if not explicitly disabled
			result[v.Key] = v.Value
		}
	}

	cfg := self.GetConfig(collection.Info.Name)

	// Add globals
	for _, v := range cfg.Globals {
		if v.Enabled || v.Enabled == false && v.Type == "" {
			result[v.Key] = v.Value
		}
	}

	// Add/override with environment variables
	env := self.GetActiveEnvironment(collection.Info.Name)
	if env != nil {
		for _, v := range env.Values {
			if v.Enabled || v.Enabled == false && v.Type == "" {
				result[v.Key] = v.Value
			}
		}
	}

	return result
}

// AddEnvironment adds a new environment
func (self *EnvironmentManager) AddEnvironment(collectionName, envName string) bool {
	cfg := self.GetConfig(collectionName)
	for _, env := range cfg.Environments {
		if env.Name == envName {
			return false
		}
	}
	cfg.Environments = append(cfg.Environments, Environment{
		Name:   envName,
		Values: []Variable{},
	})
	return true
}

// DeleteEnvironment removes an environment
func (self *EnvironmentManager) DeleteEnvironment(collectionName, envName string) bool {
	cfg := self.GetConfig(collectionName)
	for i, env := range cfg.Environments {
		if env.Name == envName {
			cfg.Environments = append(cfg.Environments[:i], cfg.Environments[i+1:]...)
			if cfg.Active == envName && len(cfg.Environments) > 0 {
				cfg.Active = cfg.Environments[0].Name
			}
			return true
		}
	}
	return false
}

// SetVariable sets a variable in the active environment
func (self *EnvironmentManager) SetVariable(collectionName, key, value string) {
	env := self.GetActiveEnvironment(collectionName)
	if env == nil {
		return
	}
	for i := range env.Values {
		if env.Values[i].Key == key {
			env.Values[i].Value = value
			return
		}
	}
	env.Values = append(env.Values, Variable{Key: key, Value: value, Enabled: true})
}

// SetGlobal sets a global variable
func (self *EnvironmentManager) SetGlobal(collectionName, key, value string) {
	cfg := self.GetConfig(collectionName)
	for i := range cfg.Globals {
		if cfg.Globals[i].Key == key {
			cfg.Globals[i].Value = value
			return
		}
	}
	cfg.Globals = append(cfg.Globals, Variable{Key: key, Value: value, Enabled: true})
}

// GetEnvironmentNames returns all environment names for a collection
func (self *EnvironmentManager) GetEnvironmentNames(collectionName string) []string {
	cfg := self.GetConfig(collectionName)
	names := make([]string, len(cfg.Environments))
	for i, env := range cfg.Environments {
		names[i] = env.Name
	}
	return names
}

// ImportDotEnv imports variables from a .env file into the active environment
func (self *EnvironmentManager) ImportDotEnv(collectionName string, variables []Variable) {
	env := self.GetActiveEnvironment(collectionName)
	if env == nil {
		return
	}

	for _, v := range variables {
		found := false
		for i := range env.Values {
			if env.Values[i].Key == v.Key {
				env.Values[i].Value = v.Value
				found = true
				break
			}
		}
		if !found {
			env.Values = append(env.Values, v)
		}
	}
}
