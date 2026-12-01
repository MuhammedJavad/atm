package subject

import (
	"net/http"
	"strings"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func (s *useCase) handler(w http.ResponseWriter, r *http.Request) {
	var in input
	scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if ok && strings.EqualFold(scheme, "Bearer") {
		in.Token = raw
	}
	id, err := s.handle(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.SetUser(r, id)
}
