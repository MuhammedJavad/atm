package edit

import "go.uber.org/fx"

var Module = fx.Module("goal.edit", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"goal.edit"`))))
