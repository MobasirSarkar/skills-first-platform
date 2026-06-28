package main

import (
	"fmt"
	"net/http"
	"os"

	authv1connect "github.com/skills-first/platform/gen/proto/go/auth/v1/authv1connect"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	pkgredis "github.com/skills-first/platform/pkg/redis"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/identity-service/internal/config"
	"github.com/skills-first/platform/services/identity-service/internal/events"
	"github.com/skills-first/platform/services/identity-service/internal/handler"
	"github.com/skills-first/platform/services/identity-service/internal/repository"
	"github.com/skills-first/platform/services/identity-service/internal/service"
	"github.com/skills-first/platform/services/identity-service/sql/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "identity-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "identity-service: %v\n", err)
		os.Exit(1)
	}

	redisClient, err := pkgredis.New(cfg.RedisURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "identity-service: redis: %v\n", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("IDENTITY", []string{"identity.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewIdentityService(
		repository.NewUserRepo(app.Pool),
		repository.NewTokenRepo(app.Pool),
		redisClient,
		pub,
		[]byte(cfg.JWTSecret),
		cfg.JWTExpiry,
		cfg.JWTRefreshTTL,
	)

	skip := []string{
		authv1connect.IdentityServiceRegisterCandidateProcedure,
		authv1connect.IdentityServiceRegisterRecruiterProcedure,
		authv1connect.IdentityServiceLoginProcedure,
		authv1connect.IdentityServiceRefreshTokenProcedure,
		authv1connect.IdentityServiceValidateTokenProcedure,
	}
	mux := http.NewServeMux()
	path, ch := authv1connect.NewIdentityServiceHandler(handler.New(svc, cfg.CookieDomain, cfg.CookieSecure, cfg.JWTRefreshTTL), app.Interceptors(skip))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
