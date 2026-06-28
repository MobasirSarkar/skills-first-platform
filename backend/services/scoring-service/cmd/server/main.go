package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	assessmentv1connect "github.com/skills-first/platform/gen/proto/go/assessment/v1/assessmentv1connect"
	candidatev1connect "github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	"github.com/skills-first/platform/gen/proto/go/scoring/v1/scoringv1connect"
	"github.com/skills-first/platform/pkg/llm"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/scoring-service/internal/config"
	"github.com/skills-first/platform/services/scoring-service/internal/events"
	"github.com/skills-first/platform/services/scoring-service/internal/handler"
	"github.com/skills-first/platform/services/scoring-service/internal/repository"
	"github.com/skills-first/platform/services/scoring-service/internal/service"
	"github.com/skills-first/platform/services/scoring-service/sql/migrations"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "scoring-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scoring-service: %v\n", err)
		os.Exit(1)
	}

	llmProvider, err := llm.New(llm.Config{
		Provider: cfg.LLMProvider,
		APIKey:   cfg.LLMAPIKey,
		Model:    cfg.LLMModel,
		BaseURL:  cfg.LLMBaseURL,
	})
	if err != nil {
		app.Log.Fatal("failed to initialize LLM provider", zap.Error(err))
	}

	assessmentClient := assessmentv1connect.NewAssessmentServiceClient(http.DefaultClient, cfg.AssessmentServiceAddr)
	candidateClient := candidatev1connect.NewCandidateServiceClient(http.DefaultClient, cfg.CandidateServiceAddr)

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("SCORING", []string{"evaluation.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewScoringService(
		repository.NewScoreRepo(app.Pool),
		llmProvider,
		assessmentClient,
		candidateClient,
		pub,
		cfg.LLMModel,
	)

	if app.JS != nil {
		consumer := events.NewConsumer(app.JS, svc)
		go func() {
			app.Log.Info("starting NATS consumer", zap.String("subject", events.SubjectAssessmentSubmitted))
			if err := consumer.Start(app.Context()); err != nil && !errors.Is(err, context.Canceled) {
				app.Log.Error("NATS consumer failed", zap.Error(err))
			}
		}()
	}

	mux := http.NewServeMux()
	path, ch := scoringv1connect.NewScoringServiceHandler(handler.New(svc), app.Interceptors(nil))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
