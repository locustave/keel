package policy

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

// PolicyConfig holds user configuration from .keel/config.yaml.
type PolicyConfig struct {
	Bundle           string   `yaml:"bundle"`
	ApprovalTimeout  string   `yaml:"approval_timeout"`
	MaxDeniedRetries int      `yaml:"max_denied_retries"`
	CustomBundles    []string `yaml:"custom_bundles"`
}

type keelConfig struct {
	Policy PolicyConfig `yaml:"policy"`
}

// DefaultConfig returns the default policy configuration.
func DefaultConfig() PolicyConfig {
	return PolicyConfig{
		Bundle:           "none",
		ApprovalTimeout:  "5m",
		MaxDeniedRetries: 3,
	}
}

// LoadConfig reads policy configuration from the given path.
// If path is empty or the file does not exist, returns defaults.
func LoadConfig(path string) (PolicyConfig, error) {
	defaults := DefaultConfig()

	if path == "" {
		return defaults, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaults, nil
		}
		return defaults, err
	}

	var cfg keelConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return defaults, err
	}

	result := cfg.Policy
	if result.Bundle == "" {
		result.Bundle = defaults.Bundle
	}
	if result.ApprovalTimeout == "" {
		result.ApprovalTimeout = defaults.ApprovalTimeout
	}
	if result.MaxDeniedRetries == 0 {
		result.MaxDeniedRetries = defaults.MaxDeniedRetries
	}

	return result, nil
}
