package postgresql

import (
	"time"

	"github.com/MuhammedJavad/atm/pkg/ddd"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
)

type goalModel struct {
	Description *string    `gorm:"column:description;type:text"`
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	CreatedAt   time.Time  `gorm:"column:created_at;<-:create;autoCreateTime:false"`
	UpdatedAt   *time.Time `gorm:"column:updated_at;<-:update;autoUpdateTime:false"`
	Title       string     `gorm:"column:title;type:varchar(300);not null"`
	Type        string     `gorm:"column:type;type:varchar(5);not null;index:ix_goals_user_type_created,priority:2"`
	ParentID    *uint64    `gorm:"column:parent_id"`
	UserID      string     `gorm:"column:user_id;type:uuid;not null;<-:create;index:ix_goals_user_type_created,priority:1"`
	In          time.Time  `gorm:"column:in;type:date;not null"`
}

func (goalModel) TableName() string { return "goals" }
func fromDomain(g goal.Goal) goalModel {
	return goalModel{
		ID:          g.ID(),
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
		Title:       g.Title,
		Description: g.Description,
		Type:        string(g.Type),
		ParentID:    g.ParentID,
		UserID:      g.User(),
		In:          g.In,
	}
}
func (m goalModel) toDomain() goal.Goal {
	return goal.Goal{
		Aggregate:   ddd.NewAggregate(m.ID, m.UserID, "goal"),
		CreatedAt:   m.CreatedAt.UTC(),
		UpdatedAt:   m.UpdatedAt,
		Title:       m.Title,
		Description: m.Description,
		Type:        goal.Type(m.Type),
		ParentID:    m.ParentID,
		In:          m.In,
	}
}
