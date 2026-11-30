package add

import (
	"time"
)

type input struct {
	Description *string   `json:"description"`
	UserID      string    `json:"-"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	In          time.Time `json:"in"`
	ParentID    *uint64   `json:"parentId"`
}

type output struct {
	EntityID uint64 `json:"entityId"`
	Message  string `json:"message"`
}
