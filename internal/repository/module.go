package repository

import (
	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
	"github.com/MuhammedJavad/atm/internal/domain/task"
	goalpostgresql "github.com/MuhammedJavad/atm/internal/repository/goal/postgresql"
	taskpostgresql "github.com/MuhammedJavad/atm/internal/repository/task/postgresql"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Repositories struct {
	Goals goal.Repository
	Tasks task.Repository
}

// Module shares one database and metrics instance across both repositories.
func Module(db *gorm.DB, metrics *metrics.Metrics) Repositories {
	return Repositories{
		Goals: goalpostgresql.New(db, metrics),
		Tasks: taskpostgresql.New(db, metrics),
	}
}
