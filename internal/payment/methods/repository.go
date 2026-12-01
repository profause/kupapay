package payment

import (
	"context"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, request PaymentMethodRequest) (*PaymentMethodResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*PaymentMethodResponse, error)
	List(ctx context.Context) ([]PaymentMethodResponse, error)
	Update(ctx context.Context, id uuid.UUID, request PaymentMethodRequest) (*PaymentMethodResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
