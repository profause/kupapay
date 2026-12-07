package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type methodStoreStub struct {
	created *CreatePaymentMethodRequest
	updated *CreatePaymentMethodRequest
	id      uuid.UUID
	err     error
}

func (s *methodStoreStub) Create(_ context.Context, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	s.created = &request
	if s.err != nil {
		return nil, s.err
	}
	return &CreatePaymentMethodResponse{ID: uuid.New(), Name: request.Name, Status: request.Status}, nil
}

func (*methodStoreStub) GetByID(context.Context, uuid.UUID) (*CreatePaymentMethodResponse, error) {
	return &CreatePaymentMethodResponse{}, nil
}

func (*methodStoreStub) List(context.Context) ([]CreatePaymentMethodResponse, error) {
	return []CreatePaymentMethodResponse{}, nil
}

func (s *methodStoreStub) Update(_ context.Context, id uuid.UUID, request CreatePaymentMethodRequest) (*CreatePaymentMethodResponse, error) {
	s.id = id
	s.updated = &request
	return &CreatePaymentMethodResponse{ID: id, Name: request.Name, Status: request.Status}, nil
}

func (s *methodStoreStub) Delete(context.Context, uuid.UUID) error {
	return s.err
}

func validCreatePaymentMethodRequest() CreatePaymentMethodRequest {
	return CreatePaymentMethodRequest{
		Name:              "Bank Transfer",
		ProviderId:        "paystack",
		SupportedCurrency: "ghs",
		FeeAccount:        "FEE-001",
		PoolAccount:       "POOL-001",
		ReferenceFormat:   "PAY-{id}",
	}
}

func TestServiceCreateNormalizesPaymentMethod(t *testing.T) {
	store := new(methodStoreStub)
	svc := &service{store: store}

	request := validCreatePaymentMethodRequest()
	request.Name = "  Bank Transfer "
	request.ProviderId = " paystack "
	request.SupportedCurrency = " ghs "
	request.Alias = " bank "
	request.Status = " active "

	if _, err := svc.Create(context.Background(), request); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created == nil {
		t.Fatal("Create() did not reach the store")
	}
	got := *store.created
	if got.Name != "Bank Transfer" || got.ProviderId != "PAYSTACK" ||
		got.SupportedCurrency != "GHS" || got.Alias != "bank" ||
		got.Status != StatusActive {
		t.Fatalf("Create() request = %+v", got)
	}
}

func TestServiceCreateDefaultsStatusToActive(t *testing.T) {
	store := new(methodStoreStub)
	svc := &service{store: store}

	request := validCreatePaymentMethodRequest()
	request.Status = ""
	if _, err := svc.Create(context.Background(), request); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.created.Status != StatusActive {
		t.Fatalf("Create() status = %q, want %q", store.created.Status, StatusActive)
	}
}

func TestServiceRejectsInvalidPaymentMethod(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreatePaymentMethodRequest)
	}{
		{name: "missing name", mutate: func(r *CreatePaymentMethodRequest) { r.Name = " " }},
		{name: "missing provider", mutate: func(r *CreatePaymentMethodRequest) { r.ProviderId = "" }},
		{name: "missing currency", mutate: func(r *CreatePaymentMethodRequest) { r.SupportedCurrency = "" }},
		{name: "missing fee account", mutate: func(r *CreatePaymentMethodRequest) { r.FeeAccount = "" }},
		{name: "missing pool account", mutate: func(r *CreatePaymentMethodRequest) { r.PoolAccount = "" }},
		{name: "missing reference format", mutate: func(r *CreatePaymentMethodRequest) { r.ReferenceFormat = "" }},
		{name: "unknown status", mutate: func(r *CreatePaymentMethodRequest) { r.Status = "PAUSED" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(methodStoreStub)
			svc := &service{store: store}
			request := validCreatePaymentMethodRequest()
			tt.mutate(&request)

			_, err := svc.Create(context.Background(), request)
			if !errors.Is(err, ErrInvalidPaymentMethod) {
				t.Fatalf("Create() error = %v, want %v", err, ErrInvalidPaymentMethod)
			}
			if store.created != nil {
				t.Fatal("Create() reached the store with an invalid request")
			}
		})
	}
}

func TestServiceUpdateUsesPathID(t *testing.T) {
	store := new(methodStoreStub)
	svc := &service{store: store}
	id := uuid.New()

	request := validCreatePaymentMethodRequest()
	request.ID = uuid.New()
	if _, err := svc.Update(context.Background(), id, request); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if store.id != id {
		t.Fatalf("Update() store id = %s, want %s", store.id, id)
	}
	if store.updated.ID != uuid.Nil {
		t.Fatalf("Update() request id = %s, want zero", store.updated.ID)
	}
}
