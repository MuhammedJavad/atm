package repository

import (
	"go.uber.org/fx"

	goalpostgresql "github.com/MuhammedJavad/atm/internal/repository/goal/postgresql"
	taskpostgresql "github.com/MuhammedJavad/atm/internal/repository/task/postgresql"
)

var Module = fx.Module("repository", fx.Provide(goalpostgresql.New, taskpostgresql.New))
