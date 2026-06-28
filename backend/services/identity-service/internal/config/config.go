package config

import (
	"os"
	"strings"

	"github.com/skills-first/platform/pkg/config"
)

// Config is the identity service configuration.
// It embeds the shared ServiceConfig.
type Config struct {
	config.ServiceConfig
	CookieDomain string // "" on localhost; ".yourdomain.com" in prod
	CookieSecure bool   // false on localhost; true in prod (HTTPS only)
}

// Load reads identity service configuration from environment variables.
func Load() (Config, error) {
	svc, err := config.Load("identity-service")
	if err != nil {
		return Config{}, err
	}
	secure := strings.ToLower(os.Getenv("COOKIE_SECURE")) == "true"
	return Config{
		ServiceConfig: svc,
		CookieDomain:  os.Getenv("COOKIE_DOMAIN"),
		CookieSecure:  secure,
	}, nil
}
