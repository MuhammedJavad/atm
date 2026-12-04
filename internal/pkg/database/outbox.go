package database

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/pkg/outbox"
)

type obRecord struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	Source      string     `gorm:"column:source;type:varchar(100);not null;index:idx_outbox_pending,priority:1"`
	Key         string     `gorm:"column:key;type:varchar(100);not null;index:idx_outbox_pending,priority:2"`
	Value       uint64     `gorm:"column:value;type:bigint;not null"`
	Err         *string    `gorm:"column:err;type:varchar(300)"`
	ProcessedAt *time.Time `gorm:"column:processed_date;index:idx_outbox_pending,priority:3"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (obRecord) TableName() string { return "outbox" }

func (r *obRecord) commit(failure error) {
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

func NewOutbox(db *gorm.DB) outbox.Outbox {
	return newOutbox(db)
}

func newRecord(m outbox.Message) obRecord {
	return obRecord{
		Source:    m.Source(),
		Key:       m.Key(),
		Value:     m.Value(),
		CreatedAt: m.CreatedAt(),
	}
}

type obAccessor struct{ db *gorm.DB }

var _ outbox.Outbox = &obAccessor{}

func newOutbox(db *gorm.DB) outbox.Outbox {
	return &obAccessor{db: db}
}

func (a *obAccessor) Save(ctx context.Context, msg outbox.Message) error {
	if msg.ID() != 0 {
		return apperr.DomainError(errors.New("outbox: cannot save an existing message"))
	}

	r := newRecord(msg)

	return RepositoryError(DB(ctx, a.db).Create(&r).Error, "outbox message")
}

func (a *obAccessor) Receive(
	ctx context.Context,
	source, key string,
	limit uint16,
) ([]outbox.Message, error) {
	if limit == 0 {
		return nil, apperr.DomainError(errors.New("outbox: limit must be positive"))
	}

	var records []obRecord
	err := DB(ctx, a.db).
		Where("source = ? AND "+a.db.Statement.Quote("key")+" = ? AND processed_date IS NULL", source, key).
		Order("id").
		Limit(int(limit)).
		Find(&records).
		Error
	if err != nil {
		return nil, RepositoryError(err, "outbox message")
	}

	messages := make([]outbox.Message, 0, len(records))
	for _, row := range records {
		m := outbox.Restore(
			row.ID,
			row.Value,
			row.CreatedAt,
			row.Source,
			row.Key,
			row.ProcessedAt,
			row.Err,
		)
		messages = append(messages, m)
	}
	return messages, nil
}

func (a *obAccessor) Commit(ctx context.Context, msg outbox.Message, failure error) error {
	if msg.ProcessedDate() != nil {
		return apperr.DomainError(errors.New("outbox: message already processed"))
	}

	r := newRecord(msg)
	r.commit(failure)

	result := DB(ctx, a.db).
		Model(&r).
		Where("id = ?", msg.ID()).
		Updates(map[string]interface{}{"err": r.Err, "processed_date": *r.ProcessedAt})
	if result.Error != nil {
		return RepositoryError(result.Error, "outbox message")
	}
	if result.RowsAffected != 1 {
		return apperr.NotFound("outbox message")
	}
	return nil
}
