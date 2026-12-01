package payment

import (
	"context"
	"errors"
	"strings"

	methods "github.com/profause/kupapay/internal/payment/methods"
	"go.uber.org/fx"
)

var ErrInvalidPaymentProvider = errors.New("payment provider fields are invalid")

type Service interface {
	Create(ctx context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	GetByID(ctx context.Context, id string) (*PaymentProviderResponse, error)
	List(ctx context.Context) ([]PaymentProviderResponse, error)
	Update(ctx context.Context, id string, request PaymentProviderRequest) (*PaymentProviderResponse, error)
	Delete(ctx context.Context, id string) error
}

var _ repository = (*Store)(nil)
var _ Service = (*service)(nil)

type service struct {
	store repository
}

type ServiceParams struct {
	fx.In

	Store repository
}

func NewService(p ServiceParams) (Service, error) {
	if p.Store == nil {
		return nil, errors.New("payment provider store is required")
	}
	return &service{store: p.Store}, nil
}

func (s *service) Create(ctx context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	normalized, err := normalizePaymentProvider(request)
	if err != nil {
		return nil, err
	}
	if normalized.ID == "" {
		return nil, ErrInvalidPaymentProvider
	}
	return s.store.Create(ctx, normalized)
}

func (s *service) GetByID(ctx context.Context, id string) (*PaymentProviderResponse, error) {
	id = normalizeProviderID(id)
	if id == "" {
		return nil, ErrInvalidPaymentProvider
	}
	return s.store.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context) ([]PaymentProviderResponse, error) {
	return s.store.List(ctx)
}

func (s *service) Update(ctx context.Context, id string, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	normalized, err := normalizePaymentProvider(request)
	if err != nil {
		return nil, err
	}
	id = normalizeProviderID(id)
	if id == "" {
		return nil, ErrInvalidPaymentProvider
	}
	return s.store.Update(ctx, id, normalized)
}

func (s *service) Delete(ctx context.Context, id string) error {
	id = normalizeProviderID(id)
	if id == "" {
		return ErrInvalidPaymentProvider
	}
	return s.store.Delete(ctx, id)
}

func normalizePaymentProvider(request PaymentProviderRequest) (PaymentProviderRequest, error) {
	request.ID = normalizeProviderID(request.ID)
	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		return request, ErrInvalidPaymentProvider
	}

	status, ok := methods.NormalizeStatus(request.Status)
	if !ok {
		return request, ErrInvalidPaymentProvider
	}
	request.Status = status
	return request, nil
}

func normalizeProviderID(id string) string {
	return strings.ToUpper(strings.TrimSpace(id))
}
