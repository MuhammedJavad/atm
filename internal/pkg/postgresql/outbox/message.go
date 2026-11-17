package postgresql

import (
	"strings"
	"time"

	"github.com/MuhammedJavad/atm/pkg/outbox"
)

type record struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	Source      string     `gorm:"column:source;type:varchar(100);not null;index:idx_outbox_pending,priority:1"`
	Key         string     `gorm:"column:key;type:varchar(100);not null;index:idx_outbox_pending,priority:2"`
	Value       uint64     `gorm:"column:value;type:bigint;not null"`
	Err         *string    `gorm:"column:err;type:varchar(300)"`
	ProcessedAt *time.Time `gorm:"column:processed_date;index:idx_outbox_pending,priority:3"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (record) TableName() string { return "outbox" }

func (r *record) commit(failure error) {
	if failure != nil {
		text := []rune(strings.ToValidUTF8(failure.Error(), "�"))
		if len(text) > 300 {
			text = text[:300]
		}
		s := string(text)
		r.Err = &s
	}

	now := time.Now()
	r.ProcessedAt = &now
}

func newRecord(m outbox.Message) record {
	return record{
		Source:    m.Source(),
		Key:       m.Key(),
		Value:     m.Value(),
		CreatedAt: m.CreatedAt(),
	}
}
