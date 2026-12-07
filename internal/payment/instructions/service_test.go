package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
)

type storeStub struct {
	resolved *ResolvedMethod
	err      error

	calls    int
	currency string
	method   string
}

func (s *storeStub) GetActiveMethod(_ context.Context, currency, method string) (*ResolvedMethod, error) {
	s.calls++
	s.currency = currency
	s.method = method
	return s.resolved, s.err
}

func activeMethod() *ResolvedMethod {
	return &ResolvedMethod{
		Method: methods.PaymentMethodModel{
			ID:                uuid.New(),
			Name:              "MTN Mobile Money",
			Type:              "MOBILEMONEY",
			ProviderID:        uuid.NewString(),
			Alias:             "MTN",
			SupportedCurrency: "GHS",
			Status:            methods.StatusActive,
			PoolAccount:       "0244000000",
			ReferenceFormat:   "KP-{id}",
		},
		Provider: &providers.PaymentProviderModel{
			Code: "MTN",
			Name: "MTN Ghana",
		},
	}
}

func TestServiceInstructionsReturnsPoolAccount(t *testing.T) {
	resolved := activeMethod()
	store := &storeStub{resolved: resolved}
	svc := &service{store: store}

	got, err := svc.Instructions(context.Background(), PaymentInstructionsRequest{
		Direction: " ghs_xof ",
		Method:    " MTN ",
	})
	if err != nil {
		t.Fatalf("Instructions() error = %v", err)
	}

	if store.calls != 1 || store.currency != "GHS" || store.method != "MTN" {
		t.Errorf("store lookup = %d/%q/%q, want 1/GHS/MTN", store.calls, store.currency, store.method)
	}
	if got.Direction != "GHS_XOF" {
		t.Errorf("direction = %q, want %q", got.Direction, "GHS_XOF")
	}
	if got.Account != resolved.Method.PoolAccount {
		t.Errorf("account = %q, want the pool account %q", got.Account, resolved.Method.PoolAccount)
	}
	if got.Method != resolved.Method.Name ||
		got.Alias != resolved.Method.Alias || got.Type != resolved.Method.Type ||
		got.Currency != resolved.Method.SupportedCurrency || got.ReferenceFormat != resolved.Method.ReferenceFormat {
		t.Errorf("method details = %+v, want the resolved payment method", got)
	}
	if got.ProviderName != "MTN Ghana" {
		t.Errorf("providerName = %q, want %q", got.ProviderName, "MTN Ghana")
	}
}

func TestServiceInstructionsRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name    string
		request PaymentInstructionsRequest
	}{
		{name: "malformed direction", request: PaymentInstructionsRequest{Direction: "GHSXOF", Method: "MTN"}},
		{name: "empty method", request: PaymentInstructionsRequest{Direction: "GHS_XOF", Method: "  "}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &storeStub{resolved: activeMethod()}
			svc := &service{store: store}

			_, err := svc.Instructions(context.Background(), tt.request)
			if !errors.Is(err, ErrInvalidInstructions) {
				t.Fatalf("Instructions() error = %v, want %v", err, ErrInvalidInstructions)
			}
			if store.calls != 0 {
				t.Errorf("store called %d times for an invalid request", store.calls)
			}
		})
	}
}

func TestServiceInstructionsPropagatesNotFound(t *testing.T) {
	svc := &service{store: &storeStub{err: ErrNotFound}}

	_, err := svc.Instructions(context.Background(), PaymentInstructionsRequest{Direction: "GHS_XOF", Method: "MTN"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Instructions() error = %v, want %v", err, ErrNotFound)
	}
}

func TestServiceInstructionsWithoutProvider(t *testing.T) {
	resolved := activeMethod()
	resolved.Provider = nil
	svc := &service{store: &storeStub{resolved: resolved}}

	got, err := svc.Instructions(context.Background(), PaymentInstructionsRequest{Direction: "GHS_XOF", Method: "MTN"})
	if err != nil {
		t.Fatalf("Instructions() error = %v", err)
	}
	if got.ProviderName != "" {
		t.Errorf("providerName = %q, want empty", got.ProviderName)
	}
	if got.Account != resolved.Method.PoolAccount {
		t.Errorf("account = %q, want %q", got.Account, resolved.Method.PoolAccount)
	}
}
