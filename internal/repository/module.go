package repository

import (
	"gorm.io/gorm"

	"github.com/MuhammedJavad/atm/internal/domain/user"
	usersql "github.com/MuhammedJavad/atm/internal/repository/user/sql"

	"github.com/MuhammedJavad/atm/internal/domain/goal"
	"github.com/MuhammedJavad/atm/internal/domain/task"
	goalsql "github.com/MuhammedJavad/atm/internal/repository/goal/sql"
	tasksql "github.com/MuhammedJavad/atm/internal/repository/task/sql"
	"github.com/MuhammedJavad/atm/pkg/metrics"
)

type Repositories struct {
	Users user.Repository
	Goals goal.Repository
	Tasks task.Repository
}

// Module shares one database and metrics instance across all repositories.
func Module(db *gorm.DB, metrics *metrics.Metrics) Repositories {
	return Repositories{
		Users: usersql.New(db),
		Goals: goalsql.New(db, metrics),
		Tasks: tasksql.New(db, metrics),
	}
}
