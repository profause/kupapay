package payment

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/routing"
	"github.com/profause/kupapay/pkg/validation"
)

type methodServiceStub struct {
	method *PaymentMethodResponse
	err    error
}

func (s *methodServiceStub) Create(context.Context, PaymentMethodRequest) (*PaymentMethodResponse, error) {
	return s.method, s.err
}

func (s *methodServiceStub) GetByID(context.Context, uuid.UUID) (*PaymentMethodResponse, error) {
	return s.method, s.err
}

func (s *methodServiceStub) List(context.Context) ([]PaymentMethodResponse, error) {
	return []PaymentMethodResponse{*s.method}, s.err
}

func (s *methodServiceStub) Update(_ context.Context, id uuid.UUID, _ PaymentMethodRequest) (*PaymentMethodResponse, error) {
	updated := *s.method
	updated.ID = id
	return &updated, s.err
}

func (s *methodServiceStub) Delete(context.Context, uuid.UUID) error {
	return s.err
}

func TestHandlerMountsPaymentMethodCRUDRoutes(t *testing.T) {
	app := fiber.New()
	service := &methodServiceStub{method: &PaymentMethodResponse{ID: uuid.New(), Name: "Bank Transfer"}}
	handler := NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	})
	handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

	id := service.method.ID.String()
	body := `{"name":"Bank Transfer","providerId":"PAYSTACK","supportedCurrency":"GHS","status":"ACTIVE","feeAccount":"FEE-001","poolAccount":"POOL-001","referenceFormat":"PAY-{id}"}`
	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/payment/methods", body: body, status: http.StatusCreated},
		{method: http.MethodGet, path: "/api/v1/payment/methods", status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/payment/methods/" + id, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/payment/methods/" + id, body: body, status: http.StatusOK},
		{method: http.MethodDelete, path: "/api/v1/payment/methods/" + id, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/payment/methods/not-a-uuid", status: http.StatusBadRequest},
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

func TestHandlerMapsPaymentMethodErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid", err: ErrInvalidPaymentMethod, status: http.StatusBadRequest},
		{name: "provider missing", err: ErrProviderNotFound, status: http.StatusBadRequest},
		{name: "fee missing", err: ErrFeeNotFound, status: http.StatusBadRequest},
		{name: "not found", err: ErrNotFound, status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			handler := NewHandler(HandlerParams{
				Service:   &methodServiceStub{method: &PaymentMethodResponse{ID: uuid.New()}, err: tt.err},
				Validator: validation.NewValidator(),
				Logger:    logger.NewNop(),
			})
			handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

			request, err := http.NewRequest(http.MethodGet, "/api/v1/payment/methods/"+uuid.New().String(), nil)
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
