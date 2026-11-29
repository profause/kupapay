package quote

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/rate"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/routing"
	"github.com/profause/kupapay/pkg/validation"
)

type handlerServiceStub struct {
	quote *Quote
}

func (s *handlerServiceStub) Create(_ context.Context, request GetQuoteDTO) (*GetQuoteResponse, error) {
	return &GetQuoteResponse{
		Identifier: request.Identifier,
		Amount:     request.Amount,
		ExpiresAt:  time.Now().Add(QuoteLifetime),
	}, nil
}

func (s *handlerServiceStub) GetByID(context.Context, uuid.UUID) (*Quote, error) {
	return s.quote, nil
}

func (s *handlerServiceStub) List(context.Context) ([]Quote, error) {
	return []Quote{*s.quote}, nil
}

func (s *handlerServiceStub) Update(_ context.Context, id uuid.UUID, request GetQuoteDTO) (*Quote, error) {
	return &Quote{ID: id, Amount: request.Amount}, nil
}

func (*handlerServiceStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func TestHandlerMountsQuoteCRUDRoutes(t *testing.T) {
	app := fiber.New()
	service := &handlerServiceStub{quote: &Quote{
		ID:        uuid.New(),
		Rate:      rate.Rate{ID: uuid.New()},
		ExpiresAt: time.Now().Add(QuoteLifetime),
	}}
	handler := NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	})
	handler.Mount(routing.NewSurfaces(routing.Config{App: app, JWTGroup: "/api/v1"}))

	id := service.quote.ID.String()
	body := `{"amount":"25.50","identifier":"merchant-1","sourceCcy":"USD","destinationCcy":"GHS"}`
	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/quotes", body: body, status: http.StatusCreated},
		{method: http.MethodGet, path: "/api/v1/quotes", status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/quotes/" + id, status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/quotes/" + id, body: body, status: http.StatusOK},
		{method: http.MethodDelete, path: "/api/v1/quotes/" + id, status: http.StatusOK},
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
