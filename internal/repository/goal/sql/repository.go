package sql

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
	dbcontext "github.com/MuhammedJavad/atm/internal/pkg/database"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Repository struct {
	*dbcontext.Repository[goal.Goal, goalModel]
	db      *gorm.DB
	metrics *metrics.Metrics
}

func New(db *gorm.DB, m *metrics.Metrics) goal.Repository {
	return &Repository{
		db:      db,
		metrics: m,
		Repository: &dbcontext.Repository[goal.Goal, goalModel]{
			DB:     db,
			Entity: "goal",
			From:   fromDomain,
			To:     func(m goalModel) goal.Goal { return m.toDomain() },
			Key:    func(g goal.Goal) (uint64, string) { return g.ID(), g.User() },
			Changes: func(g goal.Goal) map[string]any {
				return map[string]any{
					"description": g.Description,
					"title":       g.Title,
					"type":        string(g.Type),
					"parent_id":   g.ParentID,
					"in":          g.In,
					"updated_at":  g.UpdatedAt,
				}
			},
		},
	}
}

func (r *Repository) List(
	ctx context.Context,
	userID string,
	f goal.Filter,
) (result []goal.Goal, err error) {
	start := time.Now()
	defer func() { r.metrics.Observe("database", "goal.list", start, err) }()

	query := dbcontext.DB(ctx, r.db).Model(&goalModel{}).Where("user_id = ?", userID)
	if len(f.IDs) > 0 {
		query = query.Where("id IN ?", f.IDs)
	}

	if f.Type != nil {
		query = query.Where("type = ?", string(*f.Type))
	}

	if f.ParentID != nil {
		query = query.Where("parent_id = ?", *f.ParentID)
	}

	if f.Year != nil {
		begin := time.Date(*f.Year, 1, 1, 0, 0, 0, 0, time.UTC)
		end := begin.AddDate(1, 0, 0)
		query = query.Where(
			r.quoted("in")+" >= ? AND "+r.quoted("in")+" < ?",
			begin.Format(time.DateOnly),
			end.Format(time.DateOnly),
		)
	}

	if f.Month != nil {
		if r.db.Name() == "sqlite" {
			query = query.Where("CAST(strftime('%m', "+r.quoted("in")+") AS INTEGER) = ?", *f.Month)
		} else {
			query = query.Where("EXTRACT(MONTH FROM "+r.quoted("in")+") = ?", *f.Month)
		}
	}

	var models []goalModel
	if err = query.Order(r.quoted("in") + " ASC,id ASC").Find(&models).Error; err != nil {
		return nil, dbcontext.RepositoryError(err, "goal")
	}

	result = make([]goal.Goal, 0, len(models))
	for _, m := range models {
		result = append(result, m.toDomain())
	}

	return result, nil
}

func (r *Repository) quoted(column string) string { return r.db.Statement.Quote(column) }
