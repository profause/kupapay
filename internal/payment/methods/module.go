package payment

import "go.uber.org/fx"

var Module = fx.Module("payment_methods",
	fx.Provide(NewStore),
	fx.Provide(func(store *Store) repository { return store }),
	fx.Provide(NewService),
	fx.Provide(NewHandler),
)
