package fees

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
	"github.com/shopspring/decimal"
)

type feeServiceStub struct {
	fee *Fee
}

func (s *feeServiceStub) Create(context.Context, FeeRequest) (*Fee, error) {
	return s.fee, nil
}

func (s *feeServiceStub) GetByID(context.Context, uuid.UUID) (*Fee, error) {
	return s.fee, nil
}

func (s *feeServiceStub) List(context.Context) ([]Fee, error) {
	return []Fee{*s.fee}, nil
}

func (s *feeServiceStub) Update(_ context.Context, id uuid.UUID, _ FeeRequest) (*Fee, error) {
	updated := *s.fee
	updated.ID = id
	return &updated, nil
}

func (*feeServiceStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func (s *feeServiceStub) GetByDirection(context.Context, decimal.Decimal, string) (*Fee, error) {
	return s.fee, nil
}

func TestHandlerMountsFeeCRUDRoutes(t *testing.T) {
	app := fiber.New()
	service := &feeServiceStub{fee: &Fee{ID: uuid.New()}}
	handler := NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	})
	handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

	id := service.fee.ID.String()
	body := `{"direction":"USD_GHS","type":"RANGE","paymentMethod":"BANK","value":"0","ranges":[{"type":"FIXED","minimumAmount":"1","maximumAmount":"10","value":"2"}]}`
	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/fees", body: body, status: http.StatusCreated},
		{method: http.MethodGet, path: "/api/v1/fees", status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/fees/" + id, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/fees/" + id, body: body, status: http.StatusOK},
		{method: http.MethodDelete, path: "/api/v1/fees/" + id, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/fees/not-a-uuid", status: http.StatusBadRequest},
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
