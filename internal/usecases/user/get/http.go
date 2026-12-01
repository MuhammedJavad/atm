package get

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *UseCase) Handler(w http.ResponseWriter, r *http.Request) {
	var in Input
	in.UserID = httpx.User(r)
	out, err := s.Execute(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, 200, httpx.HappyResponse(out))
}
