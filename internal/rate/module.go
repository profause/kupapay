package rate

import "go.uber.org/fx"

var Module = fx.Module("rate",
	fx.Provide(NewStore),
	fx.Provide(func(store *Store) repository { return store }),
	fx.Provide(NewHandler),
	fx.Provide(NewService),
)
