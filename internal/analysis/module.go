package analysis

import "go.uber.org/fx"

var Module = fx.Module("ai-client", fx.Provide(NewHFClient))
