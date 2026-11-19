package middleware

import (
	"net/http"
	"strings"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
	accounts "github.com/MuhammedJavad/atm/internal/usecases/user"
)

func Auth(repo user.Repository, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || len(token) != 43 {
			httpx.WriteError(w, user.Unauthorized)
			return
		}
		hash := user.TokenHash(token)
		account, err := repo.Resolve(r.Context(), hash)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		ctx := accounts.WithSession(r.Context(), accounts.Session{Account: account, Hash: hash})
		next(w, r.WithContext(ctx))
	}
}
