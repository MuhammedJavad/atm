package public

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/config"
	"github.com/MuhammedJavad/atm/internal/delivery/http/middleware"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Server struct {
	engine   *http.ServeMux
	config   *config.Config
	logger   *slog.Logger
	http     *http.Server
	listener net.Listener
	errors   chan error
}

func NewServer(
	engine *http.ServeMux,
	c *config.Config,
	db *gorm.DB,
	m *metrics.Metrics,
	logger *slog.Logger,
) *Server {
	s := &Server{
		engine: engine,
		config: c,
		logger: logger,
		errors: make(chan error, 1),
	}
	live := func(w http.ResponseWriter, r *http.Request) {
		httpx.Write(w, 200, httpx.HappyResponse(map[string]string{"status": "Healthy"}))
	}
	ready := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		pool, err := db.DB()
		if err == nil {
			err = pool.PingContext(ctx)
		}
		if err == nil {
			err = db.WithContext(ctx).Exec("SELECT id FROM goals LIMIT 1").Error
		}
		if err == nil {
			err = db.WithContext(ctx).Exec("SELECT id FROM tasks LIMIT 1").Error
		}
		if err == nil {
			err = db.WithContext(ctx).
				Exec("SELECT u.id FROM users u JOIN user_sessions s ON s.user_id = u.id LIMIT 0").
				Error
		}
		if err != nil {
			httpx.Write(w, 503, httpx.SadResponse("Unavailable"))
			return
		}
		httpx.Write(w, 200, httpx.HappyResponse(map[string]string{"status": "Healthy"}))
	}
	engine.HandleFunc("GET /health", live)
	engine.HandleFunc("GET /health/live", live)
	engine.HandleFunc("GET /ready", ready)
	engine.HandleFunc("GET /health/ready", ready)
	engine.Handle("GET /metrics", promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{}))

	return s
}
func (s *Server) Run(ctx context.Context) error {
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", s.config.Serve.Address())
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	s.listener = listener

	s.http = &http.Server{
		Handler:           middleware.LocalWeb(s.engine),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		if err := s.http.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("HTTP server stopped unexpectedly", "error", err)
			s.errors <- err
		}
	}()

	s.logger.Info("HTTP server started", "component", "server", "address", listener.Addr().String())

	return nil
}
func (s *Server) Shutdown(ctx context.Context) error {
	if s.http == nil {
		return nil
	}

	if err := s.http.Shutdown(ctx); err != nil {
		// Enforce the shutdown deadline even when a handler cannot finish.
		return errors.Join(err, s.http.Close())
	}
	return nil
}

// Errors reports unexpected HTTP serve failures to the application owner.
func (s *Server) Errors() <-chan error { return s.errors }
