package quote

import "go.uber.org/fx"

var Module = fx.Module("quote",
	fx.Provide(NewStore),
	fx.Provide(func(store *Store) repository { return store }),
	fx.Provide(NewService),
	fx.Provide(NewHandler),
)
