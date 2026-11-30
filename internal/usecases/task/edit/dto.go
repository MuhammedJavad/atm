package edit

import (
	"time"
)

type input struct {
	Description *string   `json:"description"`
	ID          uint64    `json:"-"`
	UserID      string    `json:"-"`
	Completed   bool      `json:"completed"`
	Title       string    `json:"title"`
	Notes       *string   `json:"notes"`
	GoalID      *uint64   `json:"goalId"`
	WeekStart   time.Time `json:"weekStart"`
	On          time.Time `json:"on"`
	Start       *string   `json:"start"`
	End         *string   `json:"end"`
}

type output struct {
	EntityID uint64 `json:"entityId"`
	Message  string `json:"message"`
}
