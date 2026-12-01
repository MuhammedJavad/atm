package get

import (
	"log/slog"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

type Params struct {
	Users  user.Repository
	Logger *slog.Logger
}
type UseCase struct{ Params }

func New(p Params) *UseCase {
	if p.Logger == nil {
		p.Logger = slog.Default()
	}
	return &UseCase{p}
}

func Module(p Params) http.HandlerFunc { return New(p).Handler }
