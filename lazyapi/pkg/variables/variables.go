package variables

// Variable represents a key-value variable
type Variable struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`    // "string", "secret", etc.
	Enabled bool   `json:"enabled,omitempty"` // defaults to true if omitted
}

// Environment represents a named set of variables
type Environment struct {
	Name   string     `json:"name"`
	Values []Variable `json:"values"`
}

// EnvironmentSet holds all environments and globals for a collection
type EnvironmentSet struct {
	Environments []Environment `json:"environments"`
	Globals      []Variable    `json:"globals"`
	Active       string        `json:"active"` // name of active environment
}

// NewEnvironmentSet creates a new environment set with default environment
func NewEnvironmentSet() *EnvironmentSet {
	return &EnvironmentSet{
		Environments: []Environment{
			{Name: "default", Values: []Variable{}},
		},
		Globals: []Variable{},
		Active:  "default",
	}
}

// GetActiveEnvironment returns the currently active environment
func (self *EnvironmentSet) GetActiveEnvironment() *Environment {
	for i := range self.Environments {
		if self.Environments[i].Name == self.Active {
			return &self.Environments[i]
		}
	}
	// Return first environment if active not found
	if len(self.Environments) > 0 {
		return &self.Environments[0]
	}
	return nil
}

// SetActive sets the active environment by name
func (self *EnvironmentSet) SetActive(name string) bool {
	for _, env := range self.Environments {
		if env.Name == name {
			self.Active = name
			return true
		}
	}
	return false
}

// AddEnvironment adds a new environment
func (self *EnvironmentSet) AddEnvironment(name string) bool {
	// Check if already exists
	for _, env := range self.Environments {
		if env.Name == name {
			return false
		}
	}
	self.Environments = append(self.Environments, Environment{
		Name:   name,
		Values: []Variable{},
	})
	return true
}

// DeleteEnvironment removes an environment by name
func (self *EnvironmentSet) DeleteEnvironment(name string) bool {
	for i, env := range self.Environments {
		if env.Name == name {
			self.Environments = append(self.Environments[:i], self.Environments[i+1:]...)
			// If deleted active, switch to first available
			if self.Active == name && len(self.Environments) > 0 {
				self.Active = self.Environments[0].Name
			}
			return true
		}
	}
	return false
}

// GetEnvironmentNames returns list of all environment names
func (self *EnvironmentSet) GetEnvironmentNames() []string {
	names := make([]string, len(self.Environments))
	for i, env := range self.Environments {
		names[i] = env.Name
	}
	return names
}

// SetVariable sets a variable in the active environment
func (self *EnvironmentSet) SetVariable(key, value string) {
	env := self.GetActiveEnvironment()
	if env == nil {
		return
	}
	// Update existing or add new
	for i := range env.Values {
		if env.Values[i].Key == key {
			env.Values[i].Value = value
			return
		}
	}
	env.Values = append(env.Values, Variable{Key: key, Value: value, Enabled: true})
}

// SetGlobal sets a global variable
func (self *EnvironmentSet) SetGlobal(key, value string) {
	for i := range self.Globals {
		if self.Globals[i].Key == key {
			self.Globals[i].Value = value
			return
		}
	}
	self.Globals = append(self.Globals, Variable{Key: key, Value: value, Enabled: true})
}

// DeleteVariable removes a variable from the active environment
func (self *EnvironmentSet) DeleteVariable(key string) bool {
	env := self.GetActiveEnvironment()
	if env == nil {
		return false
	}
	for i, v := range env.Values {
		if v.Key == key {
			env.Values = append(env.Values[:i], env.Values[i+1:]...)
			return true
		}
	}
	return false
}

// DeleteGlobal removes a global variable
func (self *EnvironmentSet) DeleteGlobal(key string) bool {
	for i, v := range self.Globals {
		if v.Key == key {
			self.Globals = append(self.Globals[:i], self.Globals[i+1:]...)
			return true
		}
	}
	return false
}

// GetAllVariables returns merged variables (env vars override globals)
func (self *EnvironmentSet) GetAllVariables() map[string]string {
	result := make(map[string]string)

	// First add globals
	for _, v := range self.Globals {
		if v.Enabled {
			result[v.Key] = v.Value
		}
	}

	// Then add/override with environment variables
	env := self.GetActiveEnvironment()
	if env != nil {
		for _, v := range env.Values {
			if v.Enabled {
				result[v.Key] = v.Value
			}
		}
	}

	return result
}
