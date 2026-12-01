package user

import "context"

// GetInput selects a user by either ID or email, never both.
type GetInput struct {
	ID    string
	Email string
}

type Repository interface {
	Create(context.Context, *User) error
	Get(context.Context, GetInput) (User, error)
	Delete(context.Context, string) error
}
