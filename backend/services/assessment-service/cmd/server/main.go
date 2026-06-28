package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/skills-first/platform/gen/proto/go/assessment/v1/assessmentv1connect"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	pkgredis "github.com/skills-first/platform/pkg/redis"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/assessment-service/internal/config"
	"github.com/skills-first/platform/services/assessment-service/internal/events"
	"github.com/skills-first/platform/services/assessment-service/internal/handler"
	"github.com/skills-first/platform/services/assessment-service/internal/repository"
	"github.com/skills-first/platform/services/assessment-service/internal/service"
	"github.com/skills-first/platform/services/assessment-service/sql/migrations"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "assessment-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "assessment-service: %v\n", err)
		os.Exit(1)
	}

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("ASSESSMENT", []string{"assessment.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewAssessmentService(
		repository.NewAssessmentRepo(app.Pool),
		repository.NewSubmissionRepo(app.Pool),
		pub,
	)

	if seedErr := svc.SeedData(app.Context()); seedErr != nil {
		app.Log.Warn("failed to seed assessments", zap.Error(seedErr))
	}

	redisClient, redisErr := pkgredis.New(cfg.RedisURL)
	if redisErr != nil {
		fmt.Fprintf(os.Stderr, "assessment-service: redis (non-fatal): %v\n", redisErr)
		redisClient = nil
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	skip := []string{
		assessmentv1connect.AssessmentServiceListAssessmentsProcedure,
		assessmentv1connect.AssessmentServiceGetAssessmentProcedure,
		assessmentv1connect.AssessmentServiceGetSubmissionProcedure,
	}
	mux := http.NewServeMux()
	path, ch := assessmentv1connect.NewAssessmentServiceHandler(handler.New(svc, redisClient), app.Interceptors(skip))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
