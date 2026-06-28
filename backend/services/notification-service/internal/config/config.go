package config

import (
	"github.com/skills-first/platform/pkg/config"
)

// Config is the notification service configuration.
// It embeds the shared ServiceConfig.
type Config struct {
	config.ServiceConfig
}

// Load reads notification service configuration from environment variables.
func Load() (Config, error) {
	svc, err := config.Load("notification-service")
	if err != nil {
		return Config{}, err
	}
	return Config{ServiceConfig: svc}, nil
}
