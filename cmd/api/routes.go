package main

import (
	"strings"
	"time"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	// The docs package registers the Swagger 2.0 spec with swag and embeds the
	// generated OpenAPI 3 document served at /docs/openapi.json.
	"github.com/profause/kupapay/docs"
	"github.com/profause/kupapay/internal/auth"
	"github.com/profause/kupapay/internal/fees"
	instructions "github.com/profause/kupapay/internal/payment/instructions"
	methods "github.com/profause/kupapay/internal/payment/methods"
	providers "github.com/profause/kupapay/internal/payment/providers"
	transfer "github.com/profause/kupapay/internal/payment/transfer"
	"github.com/profause/kupapay/internal/quote"
	"github.com/profause/kupapay/internal/rate"
	"github.com/profause/kupapay/internal/user"
	"github.com/profause/kupapay/pkg/apiresponse"
	"github.com/profause/kupapay/pkg/config"
	"github.com/profause/kupapay/pkg/logger"
	"github.com/profause/kupapay/pkg/ratelimit"
	"github.com/profause/kupapay/pkg/routing"
)

func registerRoutes(
	cfg *config.Config,
	log *logger.Logger,
	authMiddleware *auth.Middleware,
	authHandler *auth.Handler,
	rateLimiter *ratelimit.Middleware,
	rateHandler *rate.Handler,
	userHandler *user.Handler,
	quoteHandler *quote.Handler,
	feeHandler *fees.Handler,
	methodHandler *methods.Handler,
	providerHandler *providers.Handler,
	transferHandler *transfer.Handler,
	instructionsHandler *instructions.Handler,
) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:     cfg.App.Name,
		ProxyHeader: fiber.HeaderXForwardedFor,
		// The body limit comes from the upload policy registry, not a magic
		// number: fiber rejects an oversized request before any handler runs, so
		// a limit below the largest policy cap would make that cap unreachable.
		// The headroom covers multipart overhead — boundaries and the other form
		// fields that ride along with the file.
		TrustProxy:         true,
		EnableIPValidation: true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Loopback:  true,
			Private:   true,
			LinkLocal: true,
		},
	})

	// Global middleware.
	app.Use(recover.New())
	app.Use(logger.RequestIDMiddleware(log))
	app.Use(logger.LoggingMiddleware(log, "/docs", "/health"))
	app.Use(cors.New())

	// Global IP-keyed rate limit. Applied app-wide so /health and /docs are
	// covered too — they're cheap to serve but cheap to abuse. Tighter,
	// auth-aware policies are layered on per-endpoint inside auth.Handler.
	if globalPolicy, ok := buildGlobalRateLimitPolicy(cfg.RateLimit); ok {
		app.Use(rateLimiter.Limit(globalPolicy))
	}

	// Infrastructure routes are unversioned and stable across migration phases.
	app.Get("/health", healthCheck)
	// The OpenAPI 3 document is registered before the wildcard so it is served
	// as-is; the swagger UI at /docs/ is configured to load it.
	app.Get("/docs/openapi.json", openAPIDocument)
	app.Get("/docs/*", swaggo.New(swaggo.Config{
		Title: "KupaPay API",
		URL:   "/docs/openapi.json",
	}))

	// Pre-built routers per auth scope. Handlers pick which fields to mount on.
	surfaces := routing.NewSurfaces(routing.Config{
		App:         app,
		PublicGroup: "/api/v1",
		JWTGroup:    "/api/v1",
		// Protected /api/v1 routes accept either a Bearer JWT or an X-API-Key.
		JWTMiddleware: authMiddleware.RequireAuth,
	})

	// Every handler that owns HTTP routes goes here.
	mountables := []routing.Mountable{
		authHandler,
		rateHandler,
		userHandler,
		quoteHandler,
		feeHandler,
		methodHandler,
		providerHandler,
		transferHandler,
		instructionsHandler,
	}
	for _, m := range mountables {
		m.Mount(surfaces)
	}

	return app
}

// multipartOverhead is the slack added to the body limit for multipart framing:
// part boundaries, headers, and the non-file form fields sent alongside.
const multipartOverhead = 1 << 20 // 1 MiB

// healthCheck returns the service health status.
// @Summary Check API health
// @Tags Infrastructure
// @Produce json
// @Success 200 {object} apiresponse.SuccessDoc
// @Router /health [get]
func healthCheck(c fiber.Ctx) error {
	return apiresponse.Success(c, fiber.StatusOK, fiber.Map{"status": "ok"}, "")
}

// openAPIDocument serves the OpenAPI 3 document embedded in docs.OpenAPI.
func openAPIDocument(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	return c.Send(docs.OpenAPI)
}

// buildGlobalRateLimitPolicy translates RateLimitConfig into a Policy. Returns
// ok=false when the limit is disabled or rate <= 0 so the app skips the
// middleware entirely rather than installing a no-op handler.
func buildGlobalRateLimitPolicy(cfg config.RateLimitConfig) (ratelimit.Policy, bool) {
	if !cfg.Enabled || cfg.GlobalRate <= 0 {
		return ratelimit.Policy{}, false
	}
	period, err := time.ParseDuration(strings.TrimSpace(cfg.GlobalPeriod))
	if err != nil || period <= 0 {
		period = time.Minute
	}
	return ratelimit.Policy{
		Name: "global",
		Limit: ratelimit.Limit{
			Rate:   cfg.GlobalRate,
			Burst:  cfg.GlobalRate,
			Period: period,
		},
		Key: ratelimit.KeyByIP(),
	}, true
}
