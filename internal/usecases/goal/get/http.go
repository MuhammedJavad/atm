package get

import (
	"net/http"
	"strconv"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	id, err := positiveID(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	response, err := s.handle(r.Context(), input{UserID: httpx.User(r), ID: id})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.Write(w, http.StatusOK, httpx.HappyResponse(response))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }

func positiveID(value string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("id must be a positive integer")
	}
	return id, nil
}
