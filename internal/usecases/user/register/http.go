package register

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
	httpx.Write(w, 201, httpx.HappyResponse(out))
}
