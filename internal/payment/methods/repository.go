package payment

import (
	"context"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*CreatePaymentMethodResponse, error)
	List(ctx context.Context, filter *PaymentMethodFilter) ([]CreatePaymentMethodResponse, error)
	Update(ctx context.Context, id uuid.UUID, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
