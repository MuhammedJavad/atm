package list

import (
	"log/slog"
	"net/http"
)

func Module(p Params) http.HandlerFunc {
	if p.Logger == nil {
		p.Logger = slog.Default()
	}
	return (&useCase{p}).handler
}
