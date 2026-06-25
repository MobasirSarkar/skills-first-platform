package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/nats-io/nats.go/jetstream"
	assessmentv1connect "github.com/skills-first/platform/gen/proto/go/assessment/v1/assessmentv1connect"
	candidatev1connect "github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	"github.com/skills-first/platform/gen/proto/go/scoring/v1/scoringv1connect"
	"github.com/skills-first/platform/pkg/database"
	"github.com/skills-first/platform/pkg/interceptor"
	"github.com/skills-first/platform/pkg/llm"
	pkglogger "github.com/skills-first/platform/pkg/logger"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/telemetry"
	"github.com/skills-first/platform/services/scoring-service/internal/config"
	"github.com/skills-first/platform/services/scoring-service/internal/events"
	"github.com/skills-first/platform/services/scoring-service/internal/handler"
	"github.com/skills-first/platform/services/scoring-service/internal/repository"
	"github.com/skills-first/platform/services/scoring-service/internal/service"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		zap.L().Fatal("failed to load config", zap.Error(err))
	}

	// --- Logger ---
	logLevel := zapcore.InfoLevel
	if levelErr := logLevel.Set(cfg.LogLevel); levelErr != nil {
		logLevel = zapcore.InfoLevel
	}
	log, err := pkglogger.New(pkglogger.Config{
		Level:       logLevel,
		Development: cfg.Development,
		ServiceName: cfg.ServiceName,
	})
	if err != nil {
		zap.L().Fatal("failed to create logger", zap.Error(err))
	}
	defer func() { _ = log.Sync() }()

	ctx, cancelCtx := context.WithCancel(pkglogger.IntoContext(context.Background(), log))
	defer cancelCtx()

	// --- Telemetry ---
	shutdownTelemetry, err := telemetry.Init(ctx, telemetry.Config{
		ServiceName:  cfg.ServiceName,
		OTelEndpoint: cfg.OTelEndpoint,
		Development:  cfg.Development,
	})
	if err != nil {
		log.Warn("telemetry init failed — continuing without traces", zap.Error(err))
		shutdownTelemetry = func(_ context.Context) error { return nil }
	}

	// --- Database ---
	pool, err := database.NewPool(ctx, database.DefaultConfig(cfg.DatabaseURL))
	if err != nil {
		log.Fatal("database connection failed", zap.Error(err))
	}
	defer pool.Close()

	if err := database.Migrate(pool, "sql/migrations"); err != nil {
		log.Fatal("database migration failed", zap.Error(err))
	}

	// --- LLM Provider ---
	llmCfg := llm.Config{
		Provider: cfg.LLMProvider,
		APIKey:   cfg.LLMAPIKey,
		Model:    cfg.LLMModel,
		BaseURL:  cfg.LLMBaseURL,
	}
	llmProvider, err := llm.New(llmCfg)
	if err != nil {
		log.Fatal("failed to initialize LLM provider", zap.Error(err))
	}

	// --- Downstream clients ---
	assessmentClient := assessmentv1connect.NewAssessmentServiceClient(
		http.DefaultClient,
		cfg.AssessmentServiceAddr,
	)
	candidateClient := candidatev1connect.NewCandidateServiceClient(
		http.DefaultClient,
		cfg.CandidateServiceAddr,
	)

	// --- NATS ---
	var eventPublisher *events.Publisher
	ncConn, natsErr := pkgnats.Connect(pkgnats.DefaultConfig(cfg.NATSUrl))
	if natsErr != nil {
		log.Warn("NATS connection failed — events will be dropped", zap.Error(natsErr))
		eventPublisher = events.NewPublisher(nil)
	} else {
		defer ncConn.Close()
		js, _ := jetstream.New(ncConn)
		_ = pkgnats.EnsureStream(ctx, js, pkgnats.StreamConfig("SCORING", []string{"evaluation.>"}))
		pub, pubErr := pkgnats.NewPublisher(ncConn)
		if pubErr != nil {
			log.Warn("NATS publisher init failed", zap.Error(pubErr))
			eventPublisher = events.NewPublisher(nil)
		} else {
			eventPublisher = events.NewPublisher(pub)
		}
	}

	// --- Repositories & Service ---
	scoreRepo := repository.NewScoreRepo(pool)
	svc := service.NewScoringService(
		scoreRepo,
		llmProvider,
		assessmentClient,
		candidateClient,
		eventPublisher,
		cfg.LLMModel,
	)

	// --- NATS Consumer ---
	if natsErr == nil && ncConn != nil {
		js, _ := jetstream.New(ncConn)
		consumer := events.NewConsumer(js, svc)
		go func() {
			log.Info("starting NATS consumer", zap.String("subject", events.SubjectAssessmentSubmitted))
			if err := consumer.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
				log.Error("NATS consumer failed", zap.Error(err))
			}
		}()
	}

	// --- Connect Handler ---
	h := handler.New(svc)
	skipProcedures := []string{}
	chainedInterceptors := connect.WithInterceptors(
		interceptor.Recovery(),
		interceptor.OTel(),
		interceptor.Logger(cfg.ServiceName),
		interceptor.Auth(interceptor.AuthConfig{
			Secret:         []byte(cfg.JWTSecret),
			SkipProcedures: skipProcedures,
		}),
	)

	mux := http.NewServeMux()
	path, connectHandler := scoringv1connect.NewScoringServiceHandler(h, chainedInterceptors)
	mux.Handle(path, connectHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      h2c.NewHandler(mux, &http2.Server{}),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Info("scoring-service started", zap.String("addr", cfg.Addr()))
		if serveErr := srv.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(serveErr))
		}
	}()

	<-quit
	log.Info("shutting down")

	cancelCtx() // Stop consumer and other context-bound resources

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
		log.Error("server shutdown error", zap.Error(shutdownErr))
	}
	if telemetryErr := shutdownTelemetry(shutdownCtx); telemetryErr != nil {
		log.Error("telemetry shutdown error", zap.Error(telemetryErr))
	}
	log.Info("scoring-service stopped")
}
