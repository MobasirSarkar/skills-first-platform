package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	"github.com/skills-first/platform/pkg/database"
	"github.com/skills-first/platform/pkg/interceptor"
	pkglogger "github.com/skills-first/platform/pkg/logger"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/telemetry"
	"github.com/skills-first/platform/services/candidate-service/internal/config"
	"github.com/skills-first/platform/services/candidate-service/internal/events"
	"github.com/skills-first/platform/services/candidate-service/internal/handler"
	"github.com/skills-first/platform/services/candidate-service/internal/repository"
	"github.com/skills-first/platform/services/candidate-service/internal/service"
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

	ctx := pkglogger.IntoContext(context.Background(), log)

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

	// --- NATS ---
	var eventPublisher *events.Publisher
	nc, natsErr := pkgnats.Connect(pkgnats.DefaultConfig(cfg.NATSUrl))
	if natsErr != nil {
		log.Warn("NATS connection failed — events will be dropped", zap.Error(natsErr))
		eventPublisher = events.NewPublisher(nil)
	} else {
		defer nc.Close()
		js, _ := jetstream.New(nc)
		_ = pkgnats.EnsureStream(ctx, js, pkgnats.StreamConfig("CANDIDATE", []string{"candidate.>"}))
		pub, pubErr := pkgnats.NewPublisher(nc)
		if pubErr != nil {
			log.Warn("NATS publisher init failed", zap.Error(pubErr))
			eventPublisher = events.NewPublisher(nil)
		} else {
			eventPublisher = events.NewPublisher(pub)
		}
	}

	// --- Repositories & Service ---
	candidateRepo := repository.NewCandidateRepo(pool)
	capabilityRepo := repository.NewCapabilityRepo(pool)
	summaryRepo := repository.NewSubmissionSummaryRepo(pool)
	svc := service.NewCandidateService(
		candidateRepo,
		capabilityRepo,
		summaryRepo,
		eventPublisher,
	)

	// --- Connect Handler ---
	h := handler.New(svc)
	skipProcedures := []string{
		candidatev1connect.CandidateServiceCreateCandidateProcedure,        // called post-registration
		candidatev1connect.CandidateServiceGetCandidateProcedure,           // internal: called by recruiter-service
		candidatev1connect.CandidateServiceGetCapabilityProfileProcedure,   // internal: called by recruiter-service
		candidatev1connect.CandidateServiceUpdateCapabilityScoresProcedure, // internal: called by scoring-service
	}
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
	path, connectHandler := candidatev1connect.NewCandidateServiceHandler(h, chainedInterceptors)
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
		log.Info("candidate-service started", zap.String("addr", cfg.Addr()))
		if serveErr := srv.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(serveErr))
		}
	}()

	<-quit
	log.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
		log.Error("server shutdown error", zap.Error(shutdownErr))
	}
	if telemetryErr := shutdownTelemetry(shutdownCtx); telemetryErr != nil {
		log.Error("telemetry shutdown error", zap.Error(telemetryErr))
	}
	log.Info("candidate-service stopped")
}
