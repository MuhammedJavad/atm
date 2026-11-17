package edit

import "go.uber.org/fx"

var Module = fx.Module("task.edit", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"task.edit"`))))
