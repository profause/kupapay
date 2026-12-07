package payment

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/routing"
	"github.com/profause/kupapay/pkg/validation"
)

type handlerServiceStub struct {
	instructions *PaymentInstructionsResponse
	err          error
}

func (s *handlerServiceStub) Instructions(context.Context, PaymentInstructionsRequest) (*PaymentInstructionsResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.instructions, nil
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

func postInstructions(t *testing.T, app *fiber.App, body string) int {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/v1/payment/instruction", strings.NewReader(body))
	request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test(): %v", err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestHandlerMountsInstructionRoute(t *testing.T) {
	app := newHandlerTestApp(t, &handlerServiceStub{instructions: &PaymentInstructionsResponse{
		Direction: "GHS_XOF",
		Method:    "MTN Mobile Money",
		Type:      "MOBILEMONEY",
		Currency:  "GHS",
		Account:   "0244000000",
	}})

	status := postInstructions(t, app, `{"direction":"GHS_XOF","method":"MTN"}`)
	if status != http.StatusOK {
		t.Fatalf("POST /api/v1/payment/instruction = %d, want %d", status, http.StatusOK)
	}
}

func TestHandlerRejectsInvalidInstructionPayload(t *testing.T) {
	app := newHandlerTestApp(t, &handlerServiceStub{instructions: &PaymentInstructionsResponse{}})

	if status := postInstructions(t, app, `{}`); status != http.StatusBadRequest {
		t.Fatalf("POST /api/v1/payment/instruction = %d, want %d", status, http.StatusBadRequest)
	}
}

func TestHandlerMapsInstructionErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "invalid request", err: ErrInvalidInstructions, status: http.StatusBadRequest},
		{name: "method not found", err: ErrNotFound, status: http.StatusNotFound},
		{name: "internal", err: errors.New("boom"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newHandlerTestApp(t, &handlerServiceStub{err: tt.err})

			status := postInstructions(t, app, `{"direction":"GHS_XOF","method":"MTN"}`)
			if status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
		})
	}
}
