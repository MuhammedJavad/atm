package subject

import (
	"log/slog"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	"github.com/MuhammedJavad/atm/pkg/jwt"
)

type Params struct {
	Logger    *slog.Logger
	Users     user.Repository
	Signatory jwt.Signatory
}

type useCase struct{ Params }

func Module(p Params) http.HandlerFunc {
	if p.Logger == nil {
		p.Logger = slog.Default()
	}
	return (&useCase{p}).handler
}
