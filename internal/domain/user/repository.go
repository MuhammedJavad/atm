package user

import "context"

type Repository interface {
	Create(context.Context, *Account) error
	Get(context.Context, string) (Account, error)
	GetByEmail(context.Context, string) (Account, error)
	Delete(context.Context, string) error
}
