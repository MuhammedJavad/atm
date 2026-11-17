package list

import "go.uber.org/fx"

var Module = fx.Module("task.list", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"task.list"`))))
