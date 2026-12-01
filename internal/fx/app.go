package fx

import (
	"github.com/profause/kupapay/internal/auth"
	"github.com/profause/kupapay/internal/fees"
	"github.com/profause/kupapay/internal/payment"
	"github.com/profause/kupapay/internal/quote"
	"github.com/profause/kupapay/internal/rate"
	"github.com/profause/kupapay/internal/user"
	"go.uber.org/fx"
)

var AppModule = fx.Module("app",
	InfraModule,
	auth.Module,
	fees.Module,
	payment.Module,
	rate.Module,
	user.Module,
	quote.Module,
)
