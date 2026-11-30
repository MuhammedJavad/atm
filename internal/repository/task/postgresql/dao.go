package postgresql

import (
	"time"

	"github.com/MuhammedJavad/atm/pkg/ddd"

	"github.com/MuhammedJavad/atm/internal/domain/task"
)

type taskModel struct {
	Description *string    `gorm:"column:description;type:text"`
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	CreatedAt   time.Time  `gorm:"column:created_at;<-:create;autoCreateTime:false"`
	UpdatedAt   *time.Time `gorm:"column:updated_at;<-:update;autoUpdateTime:false"`
	Title       string     `gorm:"column:title;type:varchar(300);not null"`
	Notes       *string    `gorm:"column:notes;type:varchar(1000)"`
	GoalID      *uint64    `gorm:"column:goal_id"`
	UserID      string     `gorm:"column:user_id;type:uuid;<-:create;not null;index:ix_tasks_user_on_start,priority:1"`
	Completed   bool       `gorm:"column:completed;type:boolean;not null"`
	WeekStart   time.Time  `gorm:"column:week_start;type:date;not null"`
	On          time.Time  `gorm:"column:on;type:date;not null;index:ix_tasks_user_on_start,priority:2"`
	Start       *string    `gorm:"column:start;type:time;index:ix_tasks_user_on_start,priority:3"`
	End         *string    `gorm:"column:end;type:time"`
}

func (taskModel) TableName() string { return "tasks" }
func fromDomain(t task.Task) taskModel {
	return taskModel{
		ID:          t.ID(),
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Title:       t.Title,
		Description: t.Description,
		Notes:       t.Notes,
		GoalID:      t.GoalID,
		UserID:      t.User(),
		Completed:   t.Completed,
		WeekStart:   t.WeekStart,
		On:          t.On,
		Start:       t.Start,
		End:         t.End,
	}
}
func (m taskModel) toDomain() task.Task {
	return task.Task{
		Aggregate:   ddd.NewAggregate(m.ID, m.UserID, "task"),
		CreatedAt:   m.CreatedAt.UTC(),
		UpdatedAt:   m.UpdatedAt,
		Title:       m.Title,
		Description: m.Description,
		Notes:       m.Notes,
		GoalID:      m.GoalID,
		Completed:   m.Completed,
		WeekStart:   m.WeekStart,
		On:          m.On,
		Start:       m.Start,
		End:         m.End,
	}
}
