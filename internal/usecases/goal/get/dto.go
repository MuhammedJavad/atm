package get

import (
	"time"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type output struct {
	Description *string    `json:"description"`
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Type        goal.Type  `json:"type"`
	In          string     `json:"in"`
	ParentID    *uint64    `json:"parentId"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   *time.Time `json:"updatedAt"`
}

type input struct {
	UserID string `json:"-"`
	ID     uint64 `json:"-"`
}
