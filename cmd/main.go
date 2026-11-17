package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/config"
	"github.com/MuhammedJavad/atm/internal"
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
	return serve(ctx, newApplication(cfg))
}

func newApplication(cfg *config.Config, options ...fx.Option) *fx.App {
	return fx.New(
		fx.Supply(cfg),
		fx.Provide(http.NewServeMux, internal.NewServer),
		infrastructure.Module,
		repository.Module,
		usecases.Module,
		public.Module,
		fx.Invoke(func(lifecycle fx.Lifecycle, server *internal.Server) {
			lifecycle.Append(fx.Hook{OnStart: server.Run, OnStop: server.Shutdown})
		}),
		fx.Options(options...),
	)
}

func serve(ctx context.Context, application *fx.App) error {
	if err := application.Err(); err != nil {
		return err
	}
	startCtx, cancel := context.WithTimeout(ctx, application.StartTimeout())
	err := application.Start(startCtx)
	cancel()
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
	case <-application.Done():
	}
	// A canceled signal context must not interrupt draining active requests.
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), application.StopTimeout())
	defer cancel()
	return application.Stop(stopCtx)
}
