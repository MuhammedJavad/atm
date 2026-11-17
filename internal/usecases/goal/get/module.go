package get

import "go.uber.org/fx"

var Module = fx.Module("goal.get", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"goal.get"`))))
