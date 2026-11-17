package postgresql

import (
	"context"
	"errors"

	"gorm.io/gorm"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
	"github.com/MuhammedJavad/atm/internal/pkg/postgresql"
	"github.com/MuhammedJavad/atm/pkg/outbox"
)

type accessor struct{ db *gorm.DB }

var _ outbox.Outbox = &accessor{}

func NewOutbox(db *gorm.DB) outbox.Outbox {
	return &accessor{db: db}
}

func (a *accessor) Save(ctx context.Context, msg outbox.Message) error {
	if msg.ID() != 0 {
		return apperr.DomainError(errors.New("outbox: cannot save an existing message"))
	}

	r := newRecord(msg)

	return postgresql.RepositoryError(postgresql.DB(ctx, a.db).Create(&r).Error, "outbox message")
}

func (a *accessor) Receive(
	ctx context.Context,
	source, key string,
	limit uint16,
) ([]outbox.Message, error) {
	if limit == 0 {
		return nil, apperr.DomainError(errors.New("outbox: limit must be positive"))
	}

	var records []record
	err := postgresql.DB(ctx, a.db).
		Where("source = ? AND "+a.db.Statement.Quote("key")+" = ? AND processed_date IS NULL", source, key).
		Order("id").
		Limit(int(limit)).
		Find(&records).
		Error
	if err != nil {
		return nil, postgresql.RepositoryError(err, "outbox message")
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

func (a *accessor) Commit(ctx context.Context, msg outbox.Message, failure error) error {
	if msg.ProcessedDate() != nil {
		return apperr.DomainError(errors.New("outbox: message already processed"))
	}

	r := newRecord(msg)
	r.commit(failure)

	result := postgresql.DB(ctx, a.db).
		Model(&r).
		Where("id = ?", msg.ID()).
		Updates(map[string]interface{}{"err": r.Err, "processed_date": *r.ProcessedAt})
	if result.Error != nil {
		return postgresql.RepositoryError(result.Error, "outbox message")
	}
	if result.RowsAffected != 1 {
		return apperr.NotFound("outbox message")
	}
	return nil
}
