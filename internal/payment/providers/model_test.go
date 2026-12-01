package payment

import (
	"testing"

	"github.com/google/uuid"
	payments "github.com/profause/kupapay/internal/payment/methods"
)

func TestPaymentProviderModelToResponseMapsNestedMethods(t *testing.T) {
	methodID := uuid.New()
	model := &PaymentProviderModel{
		Code:   "PAYSTACK",
		Name:   "Paystack",
		Status: "ACTIVE",
		PaymentMethods: []payments.PaymentMethodModel{{
			ID:          methodID,
			Name:        "Bank Transfer",
			ProviderID:  "PAYSTACK",
			Status:      "ACTIVE",
			FeeAccount:  "FEE-001",
			PoolAccount: "POOL-001",
		}},
	}

	got := model.ToResponse()
	if got.Code != "PAYSTACK" || got.Name != "Paystack" || got.Status != "ACTIVE" {
		t.Fatalf("ToResponse() = %+v", got)
	}
	if len(got.PaymentMethods) != 1 {
		t.Fatalf("ToResponse() methods = %d, want 1", len(got.PaymentMethods))
	}
	method := got.PaymentMethods[0]
	if method.ID != methodID || method.Name != "Bank Transfer" ||
		method.Status != "ACTIVE" || method.FeeAccount != "FEE-001" ||
		method.PoolAccount != "POOL-001" {
		t.Fatalf("ToResponse() method = %+v", method)
	}
}

func TestPaymentProviderModelToResponseReturnsEmptyMethodSlice(t *testing.T) {
	got := (&PaymentProviderModel{Code: "PAYSTACK"}).ToResponse()
	if got.PaymentMethods == nil {
		t.Fatal("ToResponse() methods = nil, want empty slice")
	}
	if len(got.PaymentMethods) != 0 {
		t.Fatalf("ToResponse() methods = %d, want 0", len(got.PaymentMethods))
	}
}
