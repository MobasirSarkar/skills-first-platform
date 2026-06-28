// Package server provides shared bootstrap logic for all microservices.
package server

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	natsio "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/cors"
	pkgconfig "github.com/skills-first/platform/pkg/config"
	"github.com/skills-first/platform/pkg/database"
	"github.com/skills-first/platform/pkg/interceptor"
	pkglogger "github.com/skills-first/platform/pkg/logger"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/telemetry"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

// App holds shared infrastructure resources for a microservice.
type App struct {
	Cfg  pkgconfig.ServiceConfig
	Log  *zap.Logger
	Pool *pgxpool.Pool
	NC   *natsio.Conn
	JS   jetstream.JetStream

	ctx         context.Context
	cancel      context.CancelFunc
	shutdownFns []func(context.Context) error
}

// Boot initializes shared infrastructure: logger, telemetry, database (+ migrations), NATS.
// cfg is the already-loaded ServiceConfig; migrationsFS embeds the service's sql/migrations/*.sql.
func Boot(cfg pkgconfig.ServiceConfig, migrationsFS fs.FS) (*App, error) {
	logLevel := zapcore.InfoLevel
	_ = logLevel.Set(cfg.LogLevel)
	log, err := pkglogger.New(pkglogger.Config{
		Level:       logLevel,
		Development: cfg.Development,
		ServiceName: cfg.ServiceName,
	})
	if err != nil {
		return nil, fmt.Errorf("server.Boot: logger: %w", err)
	}

	ctx, cancel := context.WithCancel(pkglogger.IntoContext(context.Background(), log))

	shutdownTelemetry, err := telemetry.Init(ctx, telemetry.Config{
		ServiceName:  cfg.ServiceName,
		OTelEndpoint: cfg.OTelEndpoint,
		Development:  cfg.Development,
	})
	if err != nil {
		log.Warn("telemetry init failed — continuing without traces", zap.Error(err))
		shutdownTelemetry = func(_ context.Context) error { return nil }
	}

	pool, err := database.NewPool(ctx, database.DefaultConfig(cfg.DatabaseURL))
	if err != nil {
		cancel()
		return nil, fmt.Errorf("server.Boot: database: %w", err)
	}

	if err := database.Migrate(pool, migrationsFS); err != nil {
		pool.Close()
		cancel()
		return nil, fmt.Errorf("server.Boot: migrations: %w", err)
	}

	var nc *natsio.Conn
	var js jetstream.JetStream
	if nc, err = pkgnats.Connect(pkgnats.DefaultConfig(cfg.NATSUrl)); err != nil {
		log.Warn("NATS unavailable — events will be dropped", zap.Error(err))
	} else {
		js, _ = jetstream.New(nc)
	}

	return &App{
		Cfg:         cfg,
		Log:         log,
		Pool:        pool,
		NC:          nc,
		JS:          js,
		ctx:         ctx,
		cancel:      cancel,
		shutdownFns: []func(context.Context) error{shutdownTelemetry},
	}, nil
}

// Context returns the app-level context, cancelled on shutdown.
func (a *App) Context() context.Context { return a.ctx }

// Interceptors returns chained Connect interceptors: recovery, OTel, logging, JWT auth.
func (a *App) Interceptors(skipProcedures []string) connect.Option {
	return connect.WithInterceptors(
		interceptor.Recovery(),
		interceptor.OTel(),
		interceptor.Logger(a.Cfg.ServiceName),
		interceptor.Auth(interceptor.AuthConfig{
			Secret:         []byte(a.Cfg.JWTSecret),
			SkipProcedures: skipProcedures,
		}),
	)
}

// Serve starts the HTTP/2 server, blocks until SIGTERM/SIGINT, then shuts down gracefully.
func (a *App) Serve(mux *http.ServeMux) {
	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"http://localhost:3002",
		},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Cache-Control",
			"Content-Type",
			"Connect-Protocol-Version",
			"Connect-Timeout-Ms",
			"Connect-Accept-Encoding",
			"Connect-Content-Encoding",
			"Grpc-Timeout",
			"X-Grpc-Web",
			"X-User-Agent",
		},
		ExposedHeaders: []string{
			"Connect-Content-Encoding",
			"Grpc-Status",
			"Grpc-Message",
			"Grpc-Status-Details-Bin",
		},
		AllowCredentials: true,
		MaxAge:           7200,
	})

	srv := &http.Server{
		Addr:         a.Cfg.Addr(),
		Handler:      h2c.NewHandler(corsHandler.Handler(mux), &http2.Server{}),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		a.Log.Info(a.Cfg.ServiceName+" started", zap.String("addr", a.Cfg.Addr()))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.Log.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	a.Log.Info("shutting down")
	a.cancel()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		a.Log.Error("server shutdown error", zap.Error(err))
	}
	for _, fn := range a.shutdownFns {
		if err := fn(shutdownCtx); err != nil {
			a.Log.Error("shutdown error", zap.Error(err))
		}
	}
	if a.NC != nil {
		a.NC.Close()
	}
	a.Pool.Close()
	_ = a.Log.Sync()
	a.Log.Info(a.Cfg.ServiceName + " stopped")
}
