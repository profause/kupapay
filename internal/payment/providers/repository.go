package payment

import (
	"context"

	"github.com/google/uuid"
)

type repository interface {
	Create(ctx context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*PaymentProviderResponse, error)
	List(ctx context.Context) ([]PaymentProviderResponse, error)
	Update(ctx context.Context, id uuid.UUID, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
