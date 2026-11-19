package login

import (
	"context"
	"net/http"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

type Params struct {
	Users user.Repository
	Issue func(context.Context, string) (string, error)
}
type useCase struct{ Params }

func Module(p Params) http.HandlerFunc { return (&useCase{p}).handler }
