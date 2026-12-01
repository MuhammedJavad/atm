package usecases

import (
	"log/slog"
	"net/http"

	userdelete "github.com/MuhammedJavad/atm/internal/usecases/user/delete"
	userget "github.com/MuhammedJavad/atm/internal/usecases/user/get"
	userlogin "github.com/MuhammedJavad/atm/internal/usecases/user/login"
	userregister "github.com/MuhammedJavad/atm/internal/usecases/user/register"
	"github.com/MuhammedJavad/atm/internal/usecases/user/subject"
	"github.com/MuhammedJavad/atm/pkg/jwt"

	"github.com/MuhammedJavad/atm/internal/repository"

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

type Handlers struct {
	UserSubject                                  http.HandlerFunc
	RegisterUser, LoginUser, GetUser, DeleteUser http.HandlerFunc
	ListGoal                                     http.HandlerFunc
	GetGoal                                      http.HandlerFunc
	AddGoal                                      http.HandlerFunc
	EditGoal                                     http.HandlerFunc
	DeleteGoal                                   http.HandlerFunc
	ListTask                                     http.HandlerFunc
	GetTask                                      http.HandlerFunc
	AddTask                                      http.HandlerFunc
	EditTask                                     http.HandlerFunc
	DeleteTask                                   http.HandlerFunc
}

// Module constructs each operation with its repository dependencies.
func Module(
	repositories repository.Repositories,
	logger *slog.Logger,
	signatory jwt.Signatory,
) Handlers {
	lookup := userget.New(userget.Params{Users: repositories.Users, Logger: logger})
	return Handlers{
		UserSubject:  subject.Module(subject.Params{Users: repositories.Users, Signatory: signatory, Logger: logger}),
		RegisterUser: userregister.Module(userregister.Params{Users: repositories.Users, Logger: logger}),
		LoginUser:    userlogin.Module(userlogin.Params{Users: repositories.Users, Signatory: signatory, Logger: logger}),
		GetUser:      lookup.Handler,
		DeleteUser:   userdelete.Module(userdelete.Params{Users: repositories.Users, Logger: logger}),
		ListGoal:     goallist.Module(goallist.Params{Goals: repositories.Goals, Logger: logger}),
		GetGoal:      goalget.Module(goalget.Params{Goals: repositories.Goals, Logger: logger}),
		AddGoal:      goaladd.Module(goaladd.Params{Goals: repositories.Goals, Logger: logger}),
		EditGoal:     goaledit.Module(goaledit.Params{Goals: repositories.Goals, Logger: logger}),
		DeleteGoal: goaldelete.Module(
			goaldelete.Params{Goals: repositories.Goals, Logger: logger},
		),
		ListTask: tasklist.Module(tasklist.Params{Tasks: repositories.Tasks, Logger: logger}),
		GetTask:  taskget.Module(taskget.Params{Tasks: repositories.Tasks, Logger: logger}),
		AddTask: taskadd.Module(
			taskadd.Params{Goals: repositories.Goals, Tasks: repositories.Tasks, Logger: logger},
		),
		EditTask: taskedit.Module(
			taskedit.Params{Goals: repositories.Goals, Tasks: repositories.Tasks, Logger: logger},
		),
		DeleteTask: taskdelete.Module(taskdelete.Params{Tasks: repositories.Tasks, Logger: logger}),
	}
}
