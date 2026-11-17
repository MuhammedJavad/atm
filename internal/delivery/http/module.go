package public

import "go.uber.org/fx"

var Module = fx.Module("delivery", fx.Provide(New))
