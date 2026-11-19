package remove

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
	in.UserID = httpx.User(r)
	_, err := s.handle(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
