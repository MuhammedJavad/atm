package goal

import (
	"context"
)

type Filter struct {
	IDs      []uint64
	Type     *Type
	Year     *int
	Month    *int
	ParentID *uint64
}
type Repository interface {
	Create(context.Context, *Goal) error
	Update(context.Context, Goal) error
	Get(context.Context, string, uint64) (Goal, error)
	Delete(context.Context, *Goal) error
	List(context.Context, string, Filter) ([]Goal, error)
}
