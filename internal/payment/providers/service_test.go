package payment

import (
	"context"
	"errors"
	"testing"

	methods "github.com/profause/kupapay/internal/payment/methods"
)

type providerStoreStub struct {
	created *PaymentProviderRequest
	updated *PaymentProviderRequest
	id      string
	err     error
}

func (s *providerStoreStub) Create(_ context.Context, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	s.created = &request
	if s.err != nil {
		return nil, s.err
	}
	return &PaymentProviderResponse{ID: request.ID, Name: request.Name, Status: request.Status}, nil
}

func (*providerStoreStub) GetByID(context.Context, string) (*PaymentProviderResponse, error) {
	return &PaymentProviderResponse{}, nil
}

func (*providerStoreStub) List(context.Context) ([]PaymentProviderResponse, error) {
	return []PaymentProviderResponse{}, nil
}

func (s *providerStoreStub) Update(_ context.Context, id string, request PaymentProviderRequest) (*PaymentProviderResponse, error) {
	s.id = id
	s.updated = &request
	return &PaymentProviderResponse{ID: id, Name: request.Name, Status: request.Status}, nil
}

func (s *providerStoreStub) Delete(context.Context, string) error {
	return s.err
}

func TestServiceCreateNormalizesProvider(t *testing.T) {
	store := new(providerStoreStub)
	svc := &service{store: store}

	got, err := svc.Create(context.Background(), PaymentProviderRequest{
		ID:     " paystack ",
		Name:   " Paystack ",
		Status: " active ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created == nil {
		t.Fatal("Create() did not reach the store")
	}
	if store.created.ID != "PAYSTACK" || store.created.Name != "Paystack" ||
		store.created.Status != methods.StatusActive {
		t.Fatalf("Create() request = %+v", store.created)
	}
	if got.ID != "PAYSTACK" {
		t.Fatalf("Create() response ID = %q, want PAYSTACK", got.ID)
	}
}

func TestServiceCreateDefaultsProviderStatusToActive(t *testing.T) {
	store := new(providerStoreStub)
	svc := &service{store: store}

	if _, err := svc.Create(context.Background(), PaymentProviderRequest{ID: "MTN", Name: "MTN"}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created.Status != methods.StatusActive {
		t.Fatalf("Create() status = %q, want %q", store.created.Status, methods.StatusActive)
	}
}

func TestServiceRejectsInvalidProvider(t *testing.T) {
	tests := []struct {
		name    string
		request PaymentProviderRequest
	}{
		{name: "missing id", request: PaymentProviderRequest{Name: "Paystack"}},
		{name: "missing name", request: PaymentProviderRequest{ID: "PAYSTACK"}},
		{name: "unknown status", request: PaymentProviderRequest{ID: "PAYSTACK", Name: "Paystack", Status: "PAUSED"}},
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

func TestServiceUpdateUsesPathID(t *testing.T) {
	store := new(providerStoreStub)
	svc := &service{store: store}

	_, err := svc.Update(context.Background(), " mtn ", PaymentProviderRequest{
		ID:   "paystack",
		Name: "MTN",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if store.id != "MTN" {
		t.Fatalf("Update() store id = %q, want MTN", store.id)
	}
}

func TestServiceDeleteReturnsStoreError(t *testing.T) {
	store := &providerStoreStub{err: ErrProviderInUse}
	svc := &service{store: store}

	if err := svc.Delete(context.Background(), "PAYSTACK"); !errors.Is(err, ErrProviderInUse) {
		t.Fatalf("Delete() error = %v, want %v", err, ErrProviderInUse)
	}
}
