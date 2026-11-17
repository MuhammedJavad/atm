package delete

import "go.uber.org/fx"

var Module = fx.Module("goal.delete", fx.Provide(NewUseCase, fx.Annotate(NewHandler, fx.ResultTags(`name:"goal.delete"`))))
