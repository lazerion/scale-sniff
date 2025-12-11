package service

import "go.uber.org/fx"

var Module = fx.Module("service-flow", fx.Provide(NewFlow))
