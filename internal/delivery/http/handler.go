package public

import (
	"log/slog"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/delivery/http/session"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"

	"github.com/MuhammedJavad/atm/internal/delivery/http/middleware"
	"github.com/MuhammedJavad/atm/internal/usecases"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Params struct {
	Sessions *session.Manager
	Handlers usecases.Handlers
	Metrics  *metrics.Metrics
	Logger   *slog.Logger
	Engine   *http.ServeMux
}

func New(p Params) {
	public := func(pattern, endpoint string, handler http.HandlerFunc) {
		p.Engine.Handle(pattern,
			middleware.Observability(endpoint, p.Metrics, p.Logger)(
				middleware.Secure(endpoint)(handler)))
	}

	register := func(pattern, endpoint string, handler http.HandlerFunc) {
		public(pattern, endpoint, middleware.Auth(p.Sessions, handler))
	}
	public("POST /api/v1/users", "user.register", p.Handlers.RegisterUser)
	public("POST /api/v1/sessions", "user.login", p.Handlers.LoginUser)
	register("GET /api/v1/users/me", "user.me", p.Handlers.GetUser)
	register(
		"DELETE /api/v1/sessions/current",
		"user.logout",
		func(w http.ResponseWriter, r *http.Request) {
			if err := p.Sessions.Revoke(r.Context(), middleware.Bearer(r)); err != nil {
				httpx.WriteError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		},
	)
	register("DELETE /api/v1/users/me", "user.delete", p.Handlers.DeleteUser)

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
}
