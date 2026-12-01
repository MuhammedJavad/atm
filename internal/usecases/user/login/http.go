package login

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	var in input
	if httpx.ReadJsonBody(r, &in) != nil {
		httpx.WriteBadRequest(w)
		return
	}
	out, err := s.handle(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	token, err := s.Signatory.Issue(r.Context(), out.ID)
	if err != nil {
		s.Logger.ErrorContext(r.Context(), "Failed to issue token", "handler", "user.login", "error", err)
		httpx.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.Write(w, 200, httpx.HappyResponse(map[string]string{"token": token}))
}
