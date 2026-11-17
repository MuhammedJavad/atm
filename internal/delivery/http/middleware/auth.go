package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

const DefaultUserID = "00000000-0000-4000-8000-000000000001"

func UserID(ctx context.Context) string {
	id, _ := ctx.Value(httpx.UserID).(string)
	parsed, err := uuid.Parse(id)
	if err != nil || parsed == uuid.Nil {
		return ""
	}
	return parsed.String()
}

// Auth accepts every request for v1 and assigns one local identity.
func Auth(endpoint string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(
				w,
				r.WithContext(context.WithValue(r.Context(), httpx.UserID, DefaultUserID)),
			)
		})
	}
}
