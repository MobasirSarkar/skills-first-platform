package config

import (
	"github.com/skills-first/platform/pkg/config"
)

// Config is the candidate service configuration.
// It embeds the shared ServiceConfig.
type Config struct {
	config.ServiceConfig
}

// Load reads candidate service configuration from environment variables.
func Load() (Config, error) {
	svc, err := config.Load("candidate-service")
	if err != nil {
		return Config{}, err
	}
	return Config{ServiceConfig: svc}, nil
}
