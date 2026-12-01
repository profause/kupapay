package payment

import "context"

type repository interface {
	Create(ctx context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	GetByID(ctx context.Context, id string) (*PaymentProviderResponse, error)
	List(ctx context.Context) ([]PaymentProviderResponse, error)
	Update(ctx context.Context, id string, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	Delete(ctx context.Context, id string) error
}
