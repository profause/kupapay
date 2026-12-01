package payment

import (
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	"go.uber.org/fx"
)

var Module = fx.Module("payments",
	methods.Module,
	providers.Module,
)
