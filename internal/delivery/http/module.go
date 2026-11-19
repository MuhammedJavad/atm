package public

import (
	"log/slog"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/delivery/http/session"

	"github.com/MuhammedJavad/atm/internal/usecases"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

// Module registers the business routes on the shared HTTP mux.
func Module(
	engine *http.ServeMux,
	handlers usecases.Handlers,
	metrics *metrics.Metrics,
	logger *slog.Logger,
	sessions *session.Manager,
) {
	New(
		Params{
			Sessions: sessions,
			Engine:   engine,
			Handlers: handlers,
			Metrics:  metrics,
			Logger:   logger,
		},
	)
}
