package middleware

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

func Auth(subject, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subject(w, r)
		if httpx.User(r) == "" {
			return
		}
		next(w, r)
	}
}
