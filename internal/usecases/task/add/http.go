package add

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

// createTask handles create task.
func (s *useCase) handler(w http.ResponseWriter, req *http.Request) {
	userID := httpx.User(req)
	if userID == "" {
		httpx.WriteForbidden(w)
		return
	}

	var request input
	if err := httpx.ReadJsonBody(req, &request); err != nil {
		httpx.WriteBadRequest(w)
		return
	}

	request.UserID = userID

	response, err := s.handle(req.Context(), request)

	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(response))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
