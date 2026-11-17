package get

import "go.uber.org/fx"

var Module = fx.Module("task.get", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"task.get"`))))
