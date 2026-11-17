package delete

import (
	"net/http"
	"strconv"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

// deleteGoal handles delete goal and preserve linked work.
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
	httpx.Write(w, http.StatusAccepted, httpx.HappyResponse(nil))
}

func NewHandler(c *useCase) http.HandlerFunc { return c.handler }
