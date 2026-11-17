package edit

import (
	"net/http"
	"strconv"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

// editTask handles edit task.
func (s *useCase) handler(w http.ResponseWriter, req *http.Request) {
	userID := httpx.User(req)
	if userID == "" {
		httpx.WriteForbidden(w)
		return
	}

	key, err := strconv.ParseUint(req.PathValue("id"), 10, 64)
	if err != nil || key == 0 {
		httpx.WriteBadRequest(w)
		return
	}

	var r input
	if err = httpx.ReadJsonBody(req, &r); err != nil {
		httpx.WriteBadRequest(w)
		return
	}

	r.UserID = userID
	r.ID = key

	response, err := s.handle(req.Context(), r)

	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(response))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
