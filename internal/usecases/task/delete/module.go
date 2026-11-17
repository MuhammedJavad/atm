package delete

import "go.uber.org/fx"

var Module = fx.Module("task.delete", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"task.delete"`))))
