package config

import (
	"os"

	"github.com/skills-first/platform/pkg/config"
)

// Config holds configuration parameters for the scoring-service.
type Config struct {
	config.ServiceConfig
	AssessmentServiceAddr string
	CandidateServiceAddr  string
}

// Load loads the configuration from environment variables.
func Load() (Config, error) {
	svc, err := config.Load("scoring-service")
	if err != nil {
		return Config{}, err
	}
	return Config{
		ServiceConfig:         svc,
		AssessmentServiceAddr: getenv("ASSESSMENT_SERVICE_ADDR", "http://localhost:8081"),
		CandidateServiceAddr:  getenv("CANDIDATE_SERVICE_ADDR", "http://localhost:8082"),
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
