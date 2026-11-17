package add

import "go.uber.org/fx"

var Module = fx.Module("task.add", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"task.add"`))))
