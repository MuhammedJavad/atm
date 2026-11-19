package register

import (
	"net/http"

	"github.com/MuhammedJavad/atm/internal/domain/user"
)

type Params struct{ Users user.Repository }
type useCase struct{ Params }

func Module(p Params) http.HandlerFunc { return (&useCase{p}).handler }
