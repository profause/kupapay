package auth

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/profause/kupapay/internal/authctx"
)

type stubService struct {
	byAPIKeyHash    func(ctx context.Context, hash string) (*Client, error)
	authenticateJWT func(ctx context.Context, token string) (*authctx.Principal, error)
}

func (s *stubService) AuthenticateBearer(ctx context.Context, token string) (*authctx.Principal, error) {
	if s.authenticateJWT == nil {
		return nil, ErrInvalidToken
	}
	return s.authenticateJWT(ctx, token)
}

func (s *stubService) ByAPIKeyHash(ctx context.Context, hash string) (*Client, error) {
	if s.byAPIKeyHash == nil {
		return nil, ErrNotFound
	}
	return s.byAPIKeyHash(ctx, hash)
}

func (s *stubService) ByUsername(context.Context, string) (*Client, error) {
	return nil, ErrNotFound
}

func (s *stubService) GetByID(context.Context, uuid.UUID) (*Client, error) {
	return nil, ErrNotFound
}

func (s *stubService) Create(context.Context, Client) error { return nil }

func (s *stubService) IssueToken(*Client) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (s *stubService) CreateToken(context.Context, CredentialsRequest) (*TokenResponse, error) {
	return nil, ErrInvalidCredentials
}

func newProtectedApp(t *testing.T, svc Service) (*fiber.App, *uuid.UUID) {
	t.Helper()

	seen := new(uuid.UUID)
	app := fiber.New()
	app.Get("/protected", NewMiddleware(svc).RequireAuth, func(c fiber.Ctx) error {
		principal, ok := authctx.From(c)
		if !ok {
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		*seen = principal.ClientID
		return c.SendStatus(fiber.StatusOK)
	})
	return app, seen
}

func get(t *testing.T, app *fiber.App, headers map[string]string) (int, string) {
	t.Helper()

	req := httptest.NewRequest(fiber.MethodGet, "/protected", nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request /protected: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return resp.StatusCode, string(body)
}

func TestRequireAuthAcceptsAPIKey(t *testing.T) {
	clientID := uuid.New()
	var seenHash string
	app, seenPrincipal := newProtectedApp(t, &stubService{
		byAPIKeyHash: func(_ context.Context, hash string) (*Client, error) {
			seenHash = hash
			return &Client{ID: clientID}, nil
		},
	})

	status, body := get(t, app, map[string]string{"X-API-Key": "kp_test-key"})
	if status != fiber.StatusOK {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusOK, body)
	}
	if seenHash != hashAPIKey("kp_test-key") {
		t.Errorf("looked up hash = %q, want the SHA-256 of the API key", seenHash)
	}
	if *seenPrincipal != clientID {
		t.Errorf("principal client ID = %s, want %s", *seenPrincipal, clientID)
	}
}

func TestRequireAuthRejectsUnknownAPIKey(t *testing.T) {
	app, _ := newProtectedApp(t, &stubService{
		byAPIKeyHash: func(context.Context, string) (*Client, error) {
			return nil, ErrNotFound
		},
	})

	status, body := get(t, app, map[string]string{"X-API-Key": "kp_unknown"})
	if status != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusUnauthorized, body)
	}
}

func TestRequireAuthAcceptsBearerToken(t *testing.T) {
	clientID := uuid.New()
	app, seenPrincipal := newProtectedApp(t, &stubService{
		authenticateJWT: func(_ context.Context, token string) (*authctx.Principal, error) {
			if token != "signed-token" {
				return nil, ErrInvalidToken
			}
			return &authctx.Principal{ClientID: clientID}, nil
		},
	})

	status, body := get(t, app, map[string]string{"Authorization": "Bearer signed-token"})
	if status != fiber.StatusOK {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusOK, body)
	}
	if *seenPrincipal != clientID {
		t.Errorf("principal client ID = %s, want %s", *seenPrincipal, clientID)
	}
}

func TestRequireAuthRejectsBothCredentials(t *testing.T) {
	app, _ := newProtectedApp(t, &stubService{
		byAPIKeyHash: func(context.Context, string) (*Client, error) {
			t.Error("API key must not be looked up when both credentials are sent")
			return nil, ErrNotFound
		},
		authenticateJWT: func(context.Context, string) (*authctx.Principal, error) {
			t.Error("JWT must not be verified when both credentials are sent")
			return nil, ErrInvalidToken
		},
	})

	status, body := get(t, app, map[string]string{
		"X-API-Key":     "kp_test-key",
		"Authorization": "Bearer signed-token",
	})
	if status != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusUnauthorized, body)
	}
	if !strings.Contains(body, ErrAmbiguousCredentials.Error()) {
		t.Errorf("body = %s, want it to mention %q", body, ErrAmbiguousCredentials.Error())
	}
}

func TestRequireAuthRejectsMissingCredentials(t *testing.T) {
	app, _ := newProtectedApp(t, &stubService{})

	status, body := get(t, app, nil)
	if status != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusUnauthorized, body)
	}
}

func TestRequireAuthRejectsOversizedAPIKey(t *testing.T) {
	app, _ := newProtectedApp(t, &stubService{
		byAPIKeyHash: func(context.Context, string) (*Client, error) {
			t.Error("oversized API key must be rejected before lookup")
			return nil, ErrNotFound
		},
	})

	status, body := get(t, app, map[string]string{"X-API-Key": strings.Repeat("k", 129)})
	if status != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", status, fiber.StatusUnauthorized, body)
	}
}
