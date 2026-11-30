package postgresql

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/task"
	dbcontext "github.com/MuhammedJavad/atm/internal/pkg/postgresql"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Repository struct {
	*dbcontext.Repository[task.Task, taskModel]
	db      *gorm.DB
	metrics *metrics.Metrics
}

func New(db *gorm.DB, m *metrics.Metrics) task.Repository {
	return &Repository{
		db:      db,
		metrics: m,
		Repository: &dbcontext.Repository[task.Task, taskModel]{
			DB:     db,
			Entity: "task",
			From:   fromDomain,
			To:     func(m taskModel) task.Task { return m.toDomain() },
			Key:    func(t task.Task) (uint64, string) { return t.ID(), t.User() },
			Changes: func(t task.Task) map[string]any {
				return map[string]any{
					"description": t.Description,
					"title":       t.Title,
					"notes":       t.Notes,
					"goal_id":     t.GoalID,
					"completed":   t.Completed,
					"week_start":  t.WeekStart,
					"on":          t.On,
					"start":       t.Start,
					"end":         t.End,
					"updated_at":  t.UpdatedAt,
				}
			},
		},
	}
}

func (r *Repository) List(
	ctx context.Context,
	userID string,
	f task.Filter,
) (result []task.Task, err error) {
	start := time.Now()
	defer func() { r.metrics.Observe("database", "task.list", start, err) }()

	query := dbcontext.DB(ctx, r.db).Where("user_id = ?", userID)
	if f.GoalID != nil {
		query = query.Where("goal_id = ?", *f.GoalID)
	}

	if f.Completed != nil {
		query = query.Where("completed = ?", *f.Completed)
	}

	if f.On != nil {
		query = query.Where(r.quoted("on")+" = ?", *f.On)
	}

	if f.WeekStart != nil {
		query = query.Where("week_start = ?", *f.WeekStart)
	}

	if f.GoalTree != nil {
		query = query.Where(
			"goal_id = ? OR goal_id IN (SELECT id FROM goals WHERE user_id = ? AND parent_id = ?)",
			*f.GoalTree,
			userID,
			*f.GoalTree,
		)
	}

	var models []taskModel
	if err = query.Order(r.quoted("on") + " ASC," + r.quoted("start") + " ASC,id ASC").
		Find(&models).
		Error; err != nil {
		return nil, dbcontext.RepositoryError(err, "task")
	}

	result = make([]task.Task, 0, len(models))
	for _, m := range models {
		result = append(result, m.toDomain())
	}

	return result, nil
}

func (r *Repository) quoted(column string) string { return r.db.Statement.Quote(column) }
