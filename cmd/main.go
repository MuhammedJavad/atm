package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MuhammedJavad/atm/internal/delivery/http/session"

	"github.com/MuhammedJavad/atm/config"
	public "github.com/MuhammedJavad/atm/internal/delivery/http"
	infrastructure "github.com/MuhammedJavad/atm/internal/pkg"
	"github.com/MuhammedJavad/atm/internal/repository"
	"github.com/MuhammedJavad/atm/internal/usecases"
)

// Run handles process signals and starts the application.
func Run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, args)
}

func run(ctx context.Context, args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println("Usage: atm [serve] (configured through environment variables)")
		return nil
	}
	if len(args) > 1 || (len(args) == 1 && args[0] != "serve") {
		return fmt.Errorf("usage: atm [serve]")
	}
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return err
	}
	return serve(ctx, cfg)
}

// serve owns resource lifetimes: open PostgreSQL, start HTTP, drain HTTP, close PostgreSQL.
func serve(ctx context.Context, cfg *config.Config) (err error) {
	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	dependencies, handlers, err := createDependencies(startCtx, cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dependencies.Close()) }()

	server, err := startServer(startCtx, cfg, dependencies, handlers)
	if err != nil {
		return err
	}
	cancel()

	select {
	case <-ctx.Done():
	case err = <-server.Errors():
	}
	// Keep request contexts alive while HTTP drains after a shutdown signal.
	stopCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer stop()
	return errors.Join(err, server.Shutdown(stopCtx))
}

// createDependencies constructs infrastructure, repositories, and operation handlers.
func createDependencies(
	ctx context.Context,
	cfg *config.Config,
) (*infrastructure.Dependencies, repository.Repositories, error) {
	dependencies, err := infrastructure.Module(ctx, cfg)
	if err != nil {
		return nil, repository.Repositories{}, err
	}
	repositories := repository.Module(dependencies.DB, dependencies.Metrics)
	return dependencies, repositories, nil
}

// startServer registers delivery routes and starts the HTTP listener.
func startServer(
	ctx context.Context,
	cfg *config.Config,
	dependencies *infrastructure.Dependencies,
	repositories repository.Repositories,
) (*public.Server, error) {
	mux := http.NewServeMux()
	sessions := session.New(dependencies.DB, cfg.JWTSecret)
	handlers := usecases.Module(repositories, dependencies.Logger, sessions.Issue)
	public.Module(mux, handlers, dependencies.Metrics, dependencies.Logger, sessions)
	server := public.NewServer(mux, cfg, dependencies.DB, dependencies.Metrics, dependencies.Logger)
	if err := server.Run(ctx); err != nil {
		return nil, err
	}
	return server, nil
}
