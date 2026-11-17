package usecases

import (
	"go.uber.org/fx"

	goaladd "github.com/MuhammedJavad/atm/internal/usecases/goal/add"
	goaldelete "github.com/MuhammedJavad/atm/internal/usecases/goal/delete"
	goaledit "github.com/MuhammedJavad/atm/internal/usecases/goal/edit"
	goalget "github.com/MuhammedJavad/atm/internal/usecases/goal/get"
	goallist "github.com/MuhammedJavad/atm/internal/usecases/goal/list"
	taskadd "github.com/MuhammedJavad/atm/internal/usecases/task/add"
	taskdelete "github.com/MuhammedJavad/atm/internal/usecases/task/delete"
	taskedit "github.com/MuhammedJavad/atm/internal/usecases/task/edit"
	taskget "github.com/MuhammedJavad/atm/internal/usecases/task/get"
	tasklist "github.com/MuhammedJavad/atm/internal/usecases/task/list"
)

var Module = fx.Module("usecases",
	tasklist.Module,
	taskget.Module,
	goallist.Module,
	goalget.Module,
	goaladd.Module,
	goaldelete.Module,
	goaledit.Module,
	taskadd.Module,
	taskdelete.Module,
	taskedit.Module,
)
