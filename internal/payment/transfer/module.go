package transfer

import (
	"github.com/profause/kupapay/internal/quote"
	"go.uber.org/fx"
)

var Module = fx.Module("payment_transfers",
	fx.Provide(NewStore),
	fx.Provide(func(store *Store) repository { return store }),
	fx.Provide(func(service quote.Service) quoteSource { return service }),
	fx.Provide(NewService),
	fx.Provide(NewHandler),
)
