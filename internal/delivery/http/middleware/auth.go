package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/MuhammedJavad/atm/internal/delivery/http/session"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func Bearer(r *http.Request) string {
	scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return raw
}
func Auth(s *session.Manager, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := s.Authenticate(r.Context(), Bearer(r))
		if errors.Is(err, session.ErrInvalid) {
			httpx.Write(w, 401, httpx.SadResponse("Invalid credentials or session"))
			return
		}
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), httpx.UserID, id)))
	}
}
