package task

import (
	"context"
	"time"
)

type Filter struct {
	GoalID    *uint64
	GoalTree  *uint64
	Completed *bool
	On        *time.Time
	WeekStart *time.Time
}
type Repository interface {
	Create(context.Context, *Task) error
	Update(context.Context, Task) error
	Get(context.Context, string, uint64) (Task, error)
	Delete(context.Context, *Task) error
	List(context.Context, string, Filter) ([]Task, error)
}
