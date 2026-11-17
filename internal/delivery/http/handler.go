package public

import (
	"log/slog"
	"net/http"

	"go.uber.org/fx"

	"github.com/MuhammedJavad/atm/internal/delivery/http/middleware"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Params struct {
	fx.In
	ListTask   http.HandlerFunc `name:"task.list"`
	GetTask    http.HandlerFunc `name:"task.get"`
	ListGoal   http.HandlerFunc `name:"goal.list"`
	GetGoal    http.HandlerFunc `name:"goal.get"`
	Metrics    *metrics.Metrics
	Logger     *slog.Logger
	Engine     *http.ServeMux
	AddGoal    http.HandlerFunc `name:"goal.add"`
	DeleteGoal http.HandlerFunc `name:"goal.delete"`
	EditGoal   http.HandlerFunc `name:"goal.edit"`
	AddTask    http.HandlerFunc `name:"task.add"`
	DeleteTask http.HandlerFunc `name:"task.delete"`
	EditTask   http.HandlerFunc `name:"task.edit"`
}
type Handler struct{}

func New(p Params) *Handler {
	register := func(pattern, endpoint string, handler http.HandlerFunc) {
		p.Engine.Handle(pattern,
			middleware.Observability(endpoint, p.Metrics, p.Logger)(
				middleware.Secure(endpoint)(
					middleware.Auth(endpoint)(
						handler))))
	}

	register("GET /api/v1/goals", "goal.list", p.ListGoal)
	register("GET /api/v1/goals/{id}", "goal.get", p.GetGoal)
	register("GET /api/v1/tasks", "task.list", p.ListTask)
	register("GET /api/v1/tasks/{id}", "task.get", p.GetTask)
	register("POST /api/v1/goals", "goal.add", p.AddGoal)
	register("PUT /api/v1/goals/{id}", "goal.edit", p.EditGoal)
	register("DELETE /api/v1/goals/{id}", "goal.delete", p.DeleteGoal)
	register("POST /api/v1/tasks", "task.add", p.AddTask)
	register("PUT /api/v1/tasks/{id}", "task.edit", p.EditTask)
	register("DELETE /api/v1/tasks/{id}", "task.delete", p.DeleteTask)
	return &Handler{}
}
