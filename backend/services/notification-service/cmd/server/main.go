package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/skills-first/platform/gen/proto/go/notification/v1/notificationv1connect"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/notification-service/internal/config"
	"github.com/skills-first/platform/services/notification-service/internal/events"
	"github.com/skills-first/platform/services/notification-service/internal/handler"
	"github.com/skills-first/platform/services/notification-service/internal/repository"
	"github.com/skills-first/platform/services/notification-service/internal/service"
	"github.com/skills-first/platform/services/notification-service/sql/migrations"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "notification-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "notification-service: %v\n", err)
		os.Exit(1)
	}

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("SCORING", []string{"evaluation.>"}))
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("CANDIDATE", []string{"candidate.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewNotificationService(
		repository.NewNotificationRepo(app.Pool),
		repository.NewPreferenceRepo(app.Pool),
		pub,
	)

	if app.JS != nil {
		sub := events.NewSubscriber(app.JS, svc)
		if subErr := sub.Start(app.Context()); subErr != nil {
			app.Log.Error("failed to start NATS subscriber", zap.Error(subErr))
		}
	}

	skip := []string{
		notificationv1connect.NotificationServiceSendNotificationProcedure,
	}
	mux := http.NewServeMux()
	path, ch := notificationv1connect.NewNotificationServiceHandler(handler.New(svc), app.Interceptors(skip))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
