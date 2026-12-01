package register

import (
	"log/slog"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

type Params struct {
	Users  user.Repository
	Logger *slog.Logger
}
type useCase struct{ Params }

func Module(p Params) http.HandlerFunc {
	if p.Logger == nil {
		p.Logger = slog.Default()
	}
	return (&useCase{p}).handler
}
