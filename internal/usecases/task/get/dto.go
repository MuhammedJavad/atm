package get

import (
	"time"

	"github.com/MuhammedJavad/atm/internal/domain/task"
)

type output struct {
	Description *string    `json:"description"`
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Notes       *string    `json:"notes"`
	GoalID      *uint64    `json:"goalId"`
	Completed   bool       `json:"completed"`
	On          string     `json:"on"`
	WeekStart   string     `json:"weekStart"`
	Start       *string    `json:"start"`
	End         *string    `json:"end"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
}

func viewTask(t task.Task) output {
	return output{
		t.Description,
		t.ID(),
		t.Title,
		t.Notes,
		t.GoalID,
		t.Completed,
		t.On.Format(time.DateOnly),
		t.WeekStart.Format(time.DateOnly),
		t.Start,
		t.End,
		t.CreatedAt,
		t.UpdatedAt,
	}
}

type input struct {
	UserID string `json:"-"`
	ID     uint64 `json:"-"`
}
