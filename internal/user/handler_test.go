package user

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

type handlerServiceStub struct {
	user                 *User
	getByIDCalls         int
	getByIdentifierCalls int
}

func (s *handlerServiceStub) Create(_ context.Context, user User) (*User, error) {
	user.ID = s.user.ID
	return &user, nil
}

func (s *handlerServiceStub) GetByID(context.Context, uuid.UUID) (*User, error) {
	s.getByIDCalls++
	return s.user, nil
}

func (s *handlerServiceStub) GetByIdentifier(context.Context, string) (*User, error) {
	s.getByIdentifierCalls++
	return s.user, nil
}

func (s *handlerServiceStub) List(context.Context) ([]User, error) {
	return []User{*s.user}, nil
}

func (s *handlerServiceStub) Update(_ context.Context, user User) (*User, error) {
	return &user, nil
}

func (*handlerServiceStub) Delete(context.Context, uuid.UUID) error {
	return nil
}

func TestHandlerMountsUserCRUDRoutes(t *testing.T) {
	app := fiber.New()
	service := &handlerServiceStub{user: &User{ID: uuid.New()}}
	handler := NewHandler(HandlerParams{
		Service:   service,
		Validator: validation.NewValidator(),
		Logger:    logger.NewNop(),
	})
	handler.Mount(routing.NewSurfaces(routing.Config{
		App:      app,
		JWTGroup: "/api/v1",
	}))

	id := service.user.ID.String()
	body := `{"name":"Ada Lovelace","mobileNumber":"+1 555 0100","identifier":"ada-01"}`
	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodPost, path: "/api/v1/users", body: body, status: http.StatusCreated},
		{method: http.MethodGet, path: "/api/v1/users", status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/users/" + id, status: http.StatusOK},
		{method: http.MethodGet, path: "/api/v1/users/ada-01", status: http.StatusOK},
		{method: http.MethodPut, path: "/api/v1/users/" + id, body: body, status: http.StatusOK},
		{method: http.MethodDelete, path: "/api/v1/users/" + id, status: http.StatusOK},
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
	if service.getByIDCalls != 1 || service.getByIdentifierCalls != 1 {
		t.Fatalf("GetByID calls = %d, GetByIdentifier calls = %d; want 1 each",
			service.getByIDCalls, service.getByIdentifierCalls)
	}
}
