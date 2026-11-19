package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	domain "github.com/MuhammedJavad/atm/internal/domain/user"
	"github.com/MuhammedJavad/atm/internal/pkg/httpx"
)

type Handlers struct{ Repo domain.Repository }
type credentials struct {
	Email    string
	Password string
}
type sessionKey struct{}
type Session struct {
	Account domain.Account
	Hash    []byte
}

func WithSession(ctx context.Context, s Session) context.Context {
	return context.WithValue(context.WithValue(ctx, httpx.UserID, s.Account.ID), sessionKey{}, s)
}
func current(r *http.Request) Session { return r.Context().Value(sessionKey{}).(Session) }
func (h Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if httpx.ReadJsonBody(r, &input) != nil {
		httpx.WriteBadRequest(w)
		return
	}
	email, err := domain.NormalizeEmail(input.Email)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	hash, err := domain.HashPassword(input.Password)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	a := domain.Account{ID: uuid.NewString(), Email: email, PasswordHash: hash}
	if err = h.Repo.Create(r.Context(), &a); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Write(w, 201, httpx.HappyResponse(a))
}

// Match the password verification work for unknown addresses.
const dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (h Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if httpx.ReadJsonBody(r, &input) != nil {
		httpx.WriteBadRequest(w)
		return
	}
	email, err := domain.NormalizeEmail(input.Email)
	if err != nil {
		httpx.WriteError(w, domain.Unauthorized)
		return
	}
	a, err := h.Repo.ByEmail(r.Context(), email)
	if errors.Is(err, domain.Unauthorized) {
		a.PasswordHash = dummyHash
	}
	if err != nil && !errors.Is(err, domain.Unauthorized) {
		httpx.WriteError(w, err)
		return
	}
	if !a.Verify(input.Password) || err != nil {
		httpx.WriteError(w, domain.Unauthorized)
		return
	}
	token, hash := domain.NewToken()
	if err = h.Repo.StartSession(r.Context(), a.ID, hash); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.Write(w, 200, httpx.HappyResponse(map[string]string{"token": token}))
}
func (h Handlers) Me(w http.ResponseWriter, r *http.Request) {
	httpx.Write(w, 200, httpx.HappyResponse(current(r).Account))
}
func (h Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Repo.EndSession(r.Context(), current(r).Hash); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	var input struct{ Password string }
	if httpx.ReadJsonBody(r, &input) != nil {
		httpx.WriteBadRequest(w)
		return
	}
	account := current(r).Account
	a, err := h.Repo.ByEmail(r.Context(), account.Email)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if a.ID != account.ID || !a.Verify(input.Password) {
		httpx.WriteError(w, domain.Unauthorized)
		return
	}
	if err = h.Repo.Delete(r.Context(), a.ID); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
