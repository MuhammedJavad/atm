package add

import "go.uber.org/fx"

var Module = fx.Module("goal.add", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"goal.add"`))))
