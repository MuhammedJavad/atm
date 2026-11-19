package get

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	var in input
	in.UserID = httpx.User(r)
	out, err := s.handle(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, 200, httpx.HappyResponse(out))
}
