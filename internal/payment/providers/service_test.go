package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	payment "github.com/profause/kupapay/internal/payment/methods"
)

type providerStoreStub struct {
	created *PaymentProviderRequest
	updated *PaymentProviderRequest
	ID      uuid.UUID
	err     error
}

func (s *providerStoreStub) Create(_ context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	s.created = &request
	if s.err != nil {
		return nil, s.err
	}
	return &PaymentProviderResponse{Code: request.Code, Name: request.Name, Status: request.Status}, nil
}

func (*providerStoreStub) GetByID(context.Context, uuid.UUID) (*PaymentProviderResponse, error) {
	return &PaymentProviderResponse{}, nil
}

func (*providerStoreStub) List(context.Context) ([]PaymentProviderResponse, error) {
	return []PaymentProviderResponse{}, nil
}

func (s *providerStoreStub) Update(_ context.Context, id uuid.UUID, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	s.ID = id
	s.updated = &request
	return &PaymentProviderResponse{ID: id, Code: request.Code, Name: request.Name, Status: request.Status}, nil
}

func (s *providerStoreStub) Delete(context.Context, uuid.UUID) error {
	return s.err
}

func TestServiceCreateNormalizesProvider(t *testing.T) {
	store := new(providerStoreStub)
	svc := &service{store: store}

	got, err := svc.Create(context.Background(), PaymentProviderRequest{
		Code:   " paystack ",
		Name:   " Paystack ",
		Status: " active ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created == nil {
		t.Fatal("Create() did not reach the store")
	}
	if store.created.Code != "PAYSTACK" || store.created.Name != "Paystack" ||
		store.created.Status != payment.StatusActive {
		t.Fatalf("Create() request = %+v", store.created)
	}
	if got.Code != "PAYSTACK" {
		t.Fatalf("Create() response Code = %q, want PAYSTACK", got.Code)
	}
}

func TestServiceCreateDefaultsProviderStatusToActive(t *testing.T) {
	store := new(providerStoreStub)
	svc := &service{store: store}

	if _, err := svc.Create(context.Background(), PaymentProviderRequest{Code: "MTN", Name: "MTN"}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created.Status != payment.StatusActive {
		t.Fatalf("Create() status = %q, want %q", store.created.Status, payment.StatusActive)
	}
}

func TestServiceRejectsInvalidProvider(t *testing.T) {
	tests := []struct {
		name    string
		request PaymentProviderRequest
	}{
		{name: "missing id", request: PaymentProviderRequest{Name: "Paystack"}},
		{name: "missing name", request: PaymentProviderRequest{Code: "PAYSTACK"}},
		{name: "unknown status", request: PaymentProviderRequest{Code: "PAYSTACK", Name: "Paystack", Status: "PAUSED"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(providerStoreStub)
			svc := &service{store: store}
			if _, err := svc.Create(context.Background(), tt.request); !errors.Is(err, ErrInvalidPaymentProvider) {
				t.Fatalf("Create() error = %v, want %v", err, ErrInvalidPaymentProvider)
			}
			if store.created != nil {
				t.Fatal("Create() reached the store with an invalid request")
			}
		})
	}
}
