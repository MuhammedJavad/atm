package edit

import (
	"net/http"
	"strconv"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

// editGoal handles edit goal.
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

	var request input
	if err = httpx.ReadJsonBody(req, &request); err != nil {
		httpx.WriteBadRequest(w)
		return
	}

	request.UserID = userID
	request.ID = key

	response, err := s.handle(req.Context(), request)

	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(response))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
