package transfer

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/routing"
	"github.com/profause/kupapay/pkg/validation"
	"github.com/shopspring/decimal"
)

type handlerServiceStub struct {
	transfer *TransferResponse
	err      error
}

func (s *handlerServiceStub) result() (*TransferResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.transfer, nil
}

func (s *handlerServiceStub) Create(context.Context, TransferRequest) (*TransferResponse, error) {
	return s.result()
}

func (s *handlerServiceStub) GetByID(context.Context, uuid.UUID) (*TransferResponse, error) {
	return s.result()
}

func (s *handlerServiceStub) List(context.Context) ([]TransferResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []TransferResponse{*s.transfer}, nil
}

func (s *handlerServiceStub) Update(context.Context, uuid.UUID, TransferRequest) (*TransferResponse, error) {
	return s.result()
}

func (s *handlerServiceStub) Delete(context.Context, uuid.UUID) error {
	return s.err
}

func newHandlerTestApp(t *testing.T, service Service) *fiber.App {
	t.Helper()

	app := fiber.New()
	NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	}).Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))
	return app
}

const transferBody = `{
	"amount": 500,
	"direction": "GHS_XOF",
	"reference": "KP-123456",
	"identifier": "merchant-1",
	"beneficiary": {
		"name": "Ama Kone",
		"address": "Abidjan",
		"paymentMethod": "BANK",
		"accountNumber": "CI-001"
	},
	"sender": {
		"name": "Kofi Mensah",
		"mobileNumber": "+233200000000"
	}
}`

func TestHandlerMountsTransferCRUDRoutes(t *testing.T) {
	service := &handlerServiceStub{transfer: &TransferResponse{
		ID:     uuid.New(),
		Amount: decimal.NewFromInt(500),
		Status: StatusDraft,
	}}
	app := newHandlerTestApp(t, service)
	id := service.transfer.ID.String()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "create", method: http.MethodPost, path: "/api/v1/payment/transfers", body: transferBody, status: http.StatusCreated},
		{name: "list", method: http.MethodGet, path: "/api/v1/payment/transfers", status: http.StatusOK},
		{name: "get", method: http.MethodGet, path: "/api/v1/payment/transfers/" + id, status: http.StatusOK},
		{name: "update", method: http.MethodPut, path: "/api/v1/payment/transfers/" + id, body: transferBody, status: http.StatusOK},
		{name: "delete", method: http.MethodDelete, path: "/api/v1/payment/transfers/" + id, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			}

			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("app.Test(): %v", err)
			}
			defer response.Body.Close()

			if response.StatusCode != tt.status {
				body, _ := io.ReadAll(response.Body)
				t.Fatalf("%s %s = %d, want %d: %s", tt.method, tt.path, response.StatusCode, tt.status, body)
			}
		})
	}
}

func TestHandlerRejectsInvalidRequests(t *testing.T) {
	app := newHandlerTestApp(t, &handlerServiceStub{transfer: &TransferResponse{}})

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "invalid transfer id", method: http.MethodGet, path: "/api/v1/payment/transfers/not-a-uuid"},
		{name: "invalid payload", method: http.MethodPost, path: "/api/v1/payment/transfers", body: `{"amount":0}`},
		{name: "invalid beneficiary", method: http.MethodPost, path: "/api/v1/payment/transfers", body: `{
			"amount": 500,
			"direction": "GHS_XOF",
			"reference": "KP-123456",
			"identifier": "merchant-1",
			"beneficiary": {"name": "", "address": "Abidjan", "paymentMethod": "BANK", "accountNumber": "CI-001"},
			"sender": {"name": "Kofi Mensah"}
		}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			}

			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("app.Test(): %v", err)
			}
			defer response.Body.Close()

			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("%s %s = %d, want %d", tt.method, tt.path, response.StatusCode, http.StatusBadRequest)
			}
		})
	}
}

func TestHandlerMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid transfer", err: ErrInvalidTransfer, status: http.StatusBadRequest},
		{name: "quote not found", err: ErrQuoteNotFound, status: http.StatusBadRequest},
		{name: "quote expired", err: ErrQuoteExpired, status: http.StatusGone},
		{name: "not found", err: ErrNotFound, status: http.StatusNotFound},
		{name: "conflict", err: ErrConflict, status: http.StatusConflict},
		{name: "internal", err: errors.New("boom"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newHandlerTestApp(t, &handlerServiceStub{err: tt.err})
			request := httptest.NewRequest(http.MethodGet, "/api/v1/payment/transfers/"+uuid.NewString(), nil)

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
