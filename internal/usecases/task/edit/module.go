package edit

import (
	"log/slog"
	"net/http"
)

// Module constructs the use case and exposes its HTTP handler.
func Module(params Params) http.HandlerFunc {
	if params.Logger == nil {
		params.Logger = slog.Default()
	}
	useCase := &useCase{
		Goals:  params.Goals,
		Tasks:  params.Tasks,
		Logger: params.Logger,
	}
	return useCase.handler
}
