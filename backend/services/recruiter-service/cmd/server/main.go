package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	candidatev1connect "github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	"github.com/skills-first/platform/gen/proto/go/recruiter/v1/recruiterv1connect"
	"github.com/skills-first/platform/pkg/database"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/pkg/server"
	"github.com/skills-first/platform/services/recruiter-service/internal/config"
	"github.com/skills-first/platform/services/recruiter-service/internal/events"
	"github.com/skills-first/platform/services/recruiter-service/internal/handler"
	"github.com/skills-first/platform/services/recruiter-service/internal/repository"
	"github.com/skills-first/platform/services/recruiter-service/internal/service"
	"github.com/skills-first/platform/services/recruiter-service/sql/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "recruiter-service: config: %v\n", err)
		os.Exit(1)
	}

	app, err := server.Boot(cfg.ServiceConfig, migrations.FS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "recruiter-service: %v\n", err)
		os.Exit(1)
	}

	// Cross-service candidate DB access (search/discovery)
	candidateDBURL := strings.Replace(cfg.DatabaseURL, "skills_recruiter", "skills_candidate", 1)
	candidatePool, cpErr := database.NewPool(app.Context(), database.DefaultConfig(candidateDBURL))
	if cpErr != nil {
		app.Log.Fatal("candidate database connection failed")
	}
	defer candidatePool.Close()

	getCandidateIDs := func(ctx context.Context) ([]string, error) {
		rows, err := candidatePool.Query(ctx, "SELECT id FROM candidates")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, nil
	}

	var pub *events.Publisher
	if app.NC != nil {
		_ = pkgnats.EnsureStream(app.Context(), app.JS, pkgnats.StreamConfig("RECRUITER", []string{"recruiter.>"}))
		if nPub, nErr := pkgnats.NewPublisher(app.NC); nErr == nil {
			pub = events.NewPublisher(nPub)
		}
	}
	if pub == nil {
		pub = events.NewPublisher(nil)
	}

	svc := service.NewRecruiterService(
		repository.NewRepository(app.Pool),
		pub,
		candidatev1connect.NewCandidateServiceClient(http.DefaultClient, cfg.CandidateServiceAddr),
		getCandidateIDs,
	)

	mux := http.NewServeMux()
	path, ch := recruiterv1connect.NewRecruiterServiceHandler(handler.New(svc), app.Interceptors(nil))
	mux.Handle(path, ch)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	app.Serve(mux)
}
