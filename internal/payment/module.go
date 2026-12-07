package payment

import (
	instructions "github.com/profause/kupapay/internal/payment/instructions"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	transfer "github.com/profause/kupapay/internal/payment/transfer"
	"go.uber.org/fx"
)

var Module = fx.Module("payments",
	instructions.Module,
	methods.Module,
	providers.Module,
	transfer.Module,
)
