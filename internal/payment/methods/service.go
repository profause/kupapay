package payment

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

var ErrInvalidPaymentMethod = errors.New("payment method fields are invalid")

type Service interface {
	Create(ctx context.Context, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*CreatePaymentMethodResponse, error)
	List(ctx context.Context, filter *PaymentMethodFilter) ([]CreatePaymentMethodResponse, error)
	ListSm(ctx context.Context, filter *PaymentMethodFilter) ([]PaymentMethodResponse, error)

	Update(ctx context.Context, id uuid.UUID, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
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
		return nil, errors.New("payment method store is required")
	}
	return &service{store: p.Store}, nil
}

func (s *service) Create(ctx context.Context, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	normalized, err := normalizePaymentMethod(request)
	if err != nil {
		return nil, err
	}
	return s.store.Create(ctx, normalized)
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*CreatePaymentMethodResponse, error) {
	return s.store.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context, filter *PaymentMethodFilter) ([]CreatePaymentMethodResponse, error) {
	return s.store.List(ctx, filter)
}

func (s *service) ListSm(ctx context.Context, filter *PaymentMethodFilter) ([]PaymentMethodResponse, error) {
	paymentMethods, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	shortResponses := make([]PaymentMethodResponse, len(paymentMethods))
	for i, pm := range paymentMethods {
		shortResponses[i] = *pm.ToShortResponse()
	}

	return shortResponses, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	normalized, err := normalizePaymentMethod(request)
	if err != nil {
		return nil, err
	}
	return s.store.Update(ctx, id, normalized)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Delete(ctx, id)
}

func normalizePaymentMethod(request CreatePaymentMethodRequest) (CreatePaymentMethodRequest, error) {
	request.ID = uuid.Nil
	request.Name = strings.TrimSpace(request.Name)
	request.Type = strings.TrimSpace(request.Type)
	request.ProviderId = strings.TrimSpace(request.ProviderId)
	request.Alias = strings.TrimSpace(request.Alias)
	request.Description = strings.TrimSpace(request.Description)
	request.SupportedCurrency = strings.ToUpper(strings.TrimSpace(request.SupportedCurrency))
	request.FeeAccount = strings.TrimSpace(request.FeeAccount)
	request.PoolAccount = strings.TrimSpace(request.PoolAccount)
	request.ReferenceFormat = strings.TrimSpace(request.ReferenceFormat)

	status, ok := NormalizeStatus(request.Status)
	if !ok {
		return request, ErrInvalidPaymentMethod
	}
	request.Status = status

	if request.Name == "" ||
		request.ProviderId == "" ||
		request.SupportedCurrency == "" ||
		request.FeeAccount == "" ||
		request.PoolAccount == "" ||
		request.ReferenceFormat == "" {
		return request, ErrInvalidPaymentMethod
	}
	return request, nil
}
