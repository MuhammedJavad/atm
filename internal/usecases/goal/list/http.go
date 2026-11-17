package list

import (
	"net/http"
	"strconv"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := goal.Filter{}
	if q.Has("type") {
		kind, err := goal.ParseType(q.Get("type"))
		if err != nil {
			httpx.WriteError(w, apperr.Invalid(err.Error()))
			return
		}
		f.Type = &kind
	}
	if q.Has("year") {
		value, err := strconv.Atoi(q.Get("year"))
		if err != nil || value < 1 || value > 9999 {
			httpx.WriteError(w, apperr.Invalid("invalid year"))
			return
		}
		f.Year = &value
	}
	if q.Has("month") {
		value, err := strconv.Atoi(q.Get("month"))
		if err != nil || value < 1 || value > 12 {
			httpx.WriteError(w, apperr.Invalid("invalid month"))
			return
		}
		f.Month = &value
	}
	if q.Has("parentId") {
		value, err := positiveID(q.Get("parentId"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		f.ParentID = &value
	}
	if q.Has("id") {
		for _, raw := range q["id"] {
			value, err := positiveID(raw)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			f.IDs = append(f.IDs, value)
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
