package main

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/firestore"
	"envdash/internal/handler"
	"envdash/internal/job"
	"envdash/internal/middleware"
	"envdash/internal/response"
	"envdash/internal/router"
	"envdash/internal/server"
	"envdash/internal/service"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.MustLoad()

	slog.SetLogLoggerLevel(cfg.Server.LogLevel)

	response.SetPrettyPrint(cfg.Response.PrettyPrint)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fs := firestore.MustFirestore(ctx, cfg.Database)
	defer fs.Close()

	repos := fs.InitRepositories()
	services := service.InitServices(cfg.Client, repos, fs)
	services.Health.ProbeUpstream(ctx)

	cachePurger := job.NewCachePurger(cfg.Job.CachePurgeInterval, repos.Cache)
	go cachePurger.Start(ctx)

	chained := middleware.Chain(
		middleware.JSONNotFound,
		middleware.SetRequestID,
		middleware.Logging,
		middleware.AppendSlash,
		middleware.NewAuthenticationMiddleWare(services.Authentication, cfg.Router, handler.EndpointAuth, handler.EndpointStatus, handler.EndpointSpec),
		middleware.Recover,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

	if err := srv.Run(ctx); err != nil {
		slog.Error("Server error", "err", err)
	}
}
