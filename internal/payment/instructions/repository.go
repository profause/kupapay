package payment

import (
	"context"

	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
)

type repository interface {
	GetActiveMethod(ctx context.Context, currency, method string) (*ResolvedMethod, error)
}

// ResolvedMethod is an active payment method together with its provider, when
// the provider row could be resolved.
type ResolvedMethod struct {
	Method   methods.PaymentMethodModel
	Provider *providers.PaymentProviderModel
}
