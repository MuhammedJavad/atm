package list

import "go.uber.org/fx"

var Module = fx.Module("goal.list", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"goal.list"`))))
