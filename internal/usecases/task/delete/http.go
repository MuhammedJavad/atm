package delete

import (
	"net/http"
	"strconv"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

// deleteTask handles delete task.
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

	err = s.handle(req.Context(), input{UserID: userID, ID: key})

	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, httpx.HappyResponse(map[string]any{"entityId": key, "message": "Task deleted."}))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
