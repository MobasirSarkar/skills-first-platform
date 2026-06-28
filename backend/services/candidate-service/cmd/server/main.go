package main

import (
	"fmt"
	"net/http"
	"os"

	candidatev1connect "github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	pkgredis "github.com/skills-first/platform/pkg/redis"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/candidate-service/internal/config"
	"github.com/skills-first/platform/services/candidate-service/internal/events"
	"github.com/skills-first/platform/services/candidate-service/internal/handler"
	"github.com/skills-first/platform/services/candidate-service/internal/repository"
	"github.com/skills-first/platform/services/candidate-service/internal/service"
	"github.com/skills-first/platform/services/candidate-service/sql/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "candidate-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "candidate-service: %v\n", err)
		os.Exit(1)
	}

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("CANDIDATE", []string{"candidate.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewCandidateService(
		repository.NewCandidateRepo(app.Pool),
		repository.NewCapabilityRepo(app.Pool),
		repository.NewSubmissionSummaryRepo(app.Pool),
		pub,
	)

	redisClient, redisErr := pkgredis.New(cfg.RedisURL)
	if redisErr != nil {
		fmt.Fprintf(os.Stderr, "candidate-service: redis (non-fatal): %v\n", redisErr)
		redisClient = nil
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	skip := []string{
		candidatev1connect.CandidateServiceCreateCandidateProcedure,
		candidatev1connect.CandidateServiceGetCandidateProcedure,
		candidatev1connect.CandidateServiceGetCapabilityProfileProcedure,
		candidatev1connect.CandidateServiceUpdateCapabilityScoresProcedure,
	}
	mux := http.NewServeMux()
	path, ch := candidatev1connect.NewCandidateServiceHandler(handler.New(svc, redisClient), app.Interceptors(skip))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
