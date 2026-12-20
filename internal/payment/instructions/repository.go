package payment

import (
	"context"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	transfer "github.com/profause/kupapay/internal/payment/transfer"
)

type repository interface {
	GetInstruction(ctx context.Context, direction, method string) (*ResolvedInstruction, error)
	GetDraftTransfer(ctx context.Context, identifier, direction string) (*transfer.TransferModel, error)
	Create(ctx context.Context, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error)
	Update(ctx context.Context, id uuid.UUID, request CreatePaymentInstructionRequest) (*CreatePaymentInstructionResponse, error)
}

// ResolvedMethod is an active payment method together with its provider, when
// the provider row could be resolved.
type ResolvedMethod struct {
	Method   methods.PaymentMethodModel
	Provider *providers.PaymentProviderModel
}

// ResolvedInstruction is a stored payment instruction together with the
// provider of its resolved payment method. The method is attached to the
// instruction's Method relation.
type ResolvedInstruction struct {
	Instruction PaymentInstructionModel
	Provider    *providers.PaymentProviderModel
}
