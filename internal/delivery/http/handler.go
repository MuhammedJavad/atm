package public

import (
	"context"
	"errors"
	"github.com/MuhammedJavad/atm/internal/delivery/http/session"
	"log/slog"
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/config"
	"github.com/MuhammedJavad/atm/internal/delivery/http/middleware"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
	"github.com/MuhammedJavad/atm/internal/usecases"
	"github.com/MuhammedJavad/atm/pkg/metrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Params struct {
	Sessions *session.Manager
	Config   *config.Config
	DB       *gorm.DB
	Handlers usecases.Handlers
	Metrics  *metrics.Metrics
	Logger   *slog.Logger
	// engine   *http.ServeMux
}

type Server struct {
	http   *http.Server
	errors chan error
}

// Shutdown drains active requests and closes connections when its deadline expires.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.http == nil {
		return nil
	}
	if err := s.http.Shutdown(ctx); err != nil {
		return errors.Join(err, s.http.Close())
	}
	return nil
}

// Errors reports unexpected HTTP serve failures to the application owner.
func (s *Server) Errors() <-chan error { return s.errors }

func newServer(p Params) *Server {
	engine := http.NewServeMux()

	public := func(pattern, endpoint string, handler http.HandlerFunc) {
		engine.Handle(pattern,
			middleware.Observability(endpoint, p.Metrics, p.Logger)(
				middleware.Secure(endpoint)(handler)))
	}

	register := func(pattern, endpoint string, handler http.HandlerFunc) {
		public(pattern, endpoint, middleware.Auth(p.Sessions, handler))
	}
	public("POST /api/v1/users", "user.register", p.Handlers.RegisterUser)
	public("POST /api/v1/sessions", "user.login", p.Handlers.LoginUser)
	register("GET /api/v1/users/me", "user.me", p.Handlers.GetUser)
	register("DELETE /api/v1/users/me", "user.delete", p.Handlers.DeleteUser)
	register("DELETE /api/v1/sessions/current", "user.logout", func(w http.ResponseWriter, r *http.Request) {
		if err := p.Sessions.Revoke(r.Context(), middleware.Bearer(r)); err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	register("GET /api/v1/goals", "goal.list", p.Handlers.ListGoal)
	register("GET /api/v1/goals/{id}", "goal.get", p.Handlers.GetGoal)
	register("GET /api/v1/tasks", "task.list", p.Handlers.ListTask)
	register("GET /api/v1/tasks/{id}", "task.get", p.Handlers.GetTask)
	register("POST /api/v1/goals", "goal.add", p.Handlers.AddGoal)
	register("PUT /api/v1/goals/{id}", "goal.edit", p.Handlers.EditGoal)
	register("DELETE /api/v1/goals/{id}", "goal.delete", p.Handlers.DeleteGoal)
	register("POST /api/v1/tasks", "task.add", p.Handlers.AddTask)
	register("PUT /api/v1/tasks/{id}", "task.edit", p.Handlers.EditTask)
	register("DELETE /api/v1/tasks/{id}", "task.delete", p.Handlers.DeleteTask)
	registerMetrics(engine, p)
	return &Server{
		http: &http.Server{
			Handler:           middleware.LocalWeb(engine),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		errors: make(chan error, 1),
	}
}

func registerMetrics(engine *http.ServeMux, p Params) {
	engine.HandleFunc("GET /health", health)
	engine.HandleFunc("GET /health/live", health)
	engine.HandleFunc("GET /ready", readiness(p.DB))
	engine.HandleFunc("GET /health/ready", readiness(p.DB))
	engine.Handle("GET /metrics", promhttp.HandlerFor(p.Metrics.Registry, promhttp.HandlerOpts{}))
}

func health(w http.ResponseWriter, _ *http.Request) {
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(map[string]string{"status": "Healthy"}))
}

func readiness(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		if err != nil {
			httpx.Write(w, http.StatusServiceUnavailable, httpx.SadResponse("Unavailable"))
			return
		}
		httpx.Write(w, http.StatusOK, httpx.HappyResponse(map[string]string{"status": "Healthy"}))
	}
}
