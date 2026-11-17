package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type requestIDKey struct{}
type operationKey struct{}

func RequestID(ctx context.Context) string { s, _ := ctx.Value(requestIDKey{}).(string); return s }
func Operation(ctx context.Context) string { s, _ := ctx.Value(operationKey{}).(string); return s }

func Observability(
	endpoint string,
	metric *metrics.Metrics,
	logger *slog.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rid := uuid.NewString()
			w.Header().Set("X-Request-ID", rid)
			ctx := context.WithValue(r.Context(), requestIDKey{}, rid)
			ctx = context.WithValue(ctx, operationKey{}, endpoint)
			recorder := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()
			defer func() {
				metric.HTTP(r.Method, endpoint, recorder.status)
				metric.HTTPDuration(endpoint, recorder.status, time.Since(start))
				logger.Info(
					"Request completed",
					"endpoint",
					endpoint,
					"request_id",
					rid,
					"status",
					recorder.status,
					"duration",
					time.Since(start),
				)
			}()
			next.ServeHTTP(recorder, r.WithContext(ctx))
		})
	}
}
func Secure(endpoint string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			defer func() {
				if recover() != nil {
					http.Error(w, http.StatusText(500), 500)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	written bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.written {
		return
	}
	w.status = status
	w.written = true
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
