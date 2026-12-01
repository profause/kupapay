package payment

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/routing"
	"github.com/profause/kupapay/pkg/validation"
)

type providerServiceStub struct {
	provider *PaymentProviderResponse
	err      error
}

func (s *providerServiceStub) Create(context.Context, PaymentProviderRequest) (*PaymentProviderResponse, error) {
	return s.provider, s.err
}

func (s *providerServiceStub) GetByID(context.Context, string) (*PaymentProviderResponse, error) {
	return s.provider, s.err
}

func (s *providerServiceStub) List(context.Context) ([]PaymentProviderResponse, error) {
	return []PaymentProviderResponse{*s.provider}, s.err
}

func (s *providerServiceStub) Update(context.Context, string, PaymentProviderRequest) (*PaymentProviderResponse, error) {
	return s.provider, s.err
}

func (s *providerServiceStub) Delete(context.Context, string) error {
	return s.err
}

func TestHandlerMountsPaymentProviderCRUDRoutes(t *testing.T) {
	app := fiber.New()
	service := &providerServiceStub{provider: &PaymentProviderResponse{ID: "PAYSTACK", Name: "Paystack"}}
	handler := NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	})
	handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

	body := `{"id":"PAYSTACK","name":"Paystack","status":"ACTIVE"}`
	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/payment/providers", body: body, status: http.StatusCreated},
		{method: http.MethodGet, path: "/api/v1/payment/providers", status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/payment/providers/PAYSTACK", status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/payment/providers/PAYSTACK", body: body, status: http.StatusOK},
		{method: http.MethodDelete, path: "/api/v1/payment/providers/PAYSTACK", status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			request, err := http.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			if tt.body != "" {
				request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("app.Test(): %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
		})
	}
}

func TestHandlerMapsPaymentProviderErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid", err: ErrInvalidPaymentProvider, status: http.StatusBadRequest},
		{name: "not found", err: ErrNotFound, status: http.StatusNotFound},
		{name: "duplicate", err: ErrConflict, status: http.StatusConflict},
		{name: "in use", err: ErrProviderInUse, status: http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			handler := NewHandler(HandlerParams{
				Service:   &providerServiceStub{provider: &PaymentProviderResponse{ID: "PAYSTACK"}, err: tt.err},
				Validator: validation.NewValidator(),
				Logger:    logger.NewNop(),
			})
			handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

			request, err := http.NewRequest(http.MethodGet, "/api/v1/payment/providers/PAYSTACK", nil)
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("app.Test(): %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
		})
	}
}
