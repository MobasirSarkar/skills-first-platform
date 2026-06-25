package config

import (
	"os"
	"strings"

	"github.com/skills-first/platform/pkg/config"
)

// Config is the recruiter service configuration.
type Config struct {
	config.ServiceConfig
	CandidateServiceAddr string
}

// Load reads recruiter service configuration from environment variables.
func Load() (Config, error) {
	svc, err := config.Load("recruiter-service")
	if err != nil {
		return Config{}, err
	}
	addr := os.Getenv("CANDIDATE_SERVICE_ADDR")
	if addr == "" {
		addr = "http://localhost:8002"
	}
	if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		if strings.HasPrefix(addr, ":") {
			addr = "http://localhost" + addr
		} else {
			addr = "http://" + addr
		}
	}
	return Config{
		ServiceConfig:        svc,
		CandidateServiceAddr: addr,
	}, nil
}
