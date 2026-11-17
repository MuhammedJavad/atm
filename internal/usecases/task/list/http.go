package list

import (
	"net/http"
	"strconv"
	"time"

	"github.com/MuhammedJavad/atm/internal/domain/task"
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := task.Filter{}
	for name, target := range map[string]**uint64{"goalId": &f.GoalID, "goalTree": &f.GoalTree} {
		if q.Has(name) {
			value, err := positiveID(q.Get(name))
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			*target = &value
		}
	}
	if q.Has("completed") {
		value, err := strconv.ParseBool(q.Get("completed"))
		if err != nil {
			httpx.WriteError(w, apperr.Invalid("invalid completed filter"))
			return
		}
		f.Completed = &value
	}
	for name, target := range map[string]**time.Time{"on": &f.On, "weekStart": &f.WeekStart} {
		if q.Has(name) {
			value, err := time.Parse(time.DateOnly, q.Get(name))
			if err != nil {
				httpx.WriteError(w, apperr.Invalid("invalid date filter"))
				return
			}
			*target = &value
		}
	}
	response, err := s.handle(r.Context(), input{UserID: httpx.User(r), Filter: f})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(response))
}
func positiveID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("id must be a positive integer")
	}
	return id, nil
}
func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
