package metric

import "go.uber.org/fx"

var Module = fx.Module("metric-fetcher", fx.Provide(NewFetcher))
