//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d .,../../internal/auth,../../internal/user,../../internal/rate,../../internal/quote,../../internal/fees,../../internal/payment/methods,../../internal/payment/providers,../../internal/payment/transfer,../../internal/payment/instructions,../../pkg/apiresponse -o ../../docs

package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"github.com/profause/kupapay/internal/fx"
	"github.com/profause/kupapay/pkg/apiresponse"
	"github.com/profause/kupapay/pkg/env"
	"github.com/shopspring/decimal"
	uberfx "go.uber.org/fx"
)

// @title KupaPay API
// @version 1.0
// @description API documentation for KupaPay. Protected /api/v1 routes accept an API key or a Bearer JWT; sign-up and token issuance are public.
// @BasePath /
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Use the value "Bearer <token>".
func main() {
	configureDecimalJSON()

	if err := godotenv.Load(); err != nil {
		fmt.Println(".env not found")
	}
	app := uberfx.New(
		fx.AppModule,
		uberfx.Provide(registerRoutes),
		uberfx.Invoke(startServer),
		//uberfx.NopLogger,
	)
	app.Run()
}

// configureDecimalJSON makes decimal values encode as JSON numbers instead of
// quoted strings. It must run once before any response is written.
func configureDecimalJSON() {
	decimal.MarshalJSONWithoutQuotes = true
}

func apiErrorHandler(c fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	message := "internal server error"
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		status = fiberErr.Code
		if status < fiber.StatusInternalServerError {
			message = fiberErr.Message
		}
	}
	if status >= fiber.StatusInternalServerError {
		log.Printf("HTTP request failed: %v", err)
	}
	return apiresponse.Failure(c, status, message)
}

func startServer(lc uberfx.Lifecycle, app *fiber.App, shutdowner uberfx.Shutdowner) {
	stopping := make(chan struct{})

	lc.Append(uberfx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				addr := fmt.Sprintf(":%s", env.GetString("APP_ADDR", "3000"))
				println("Starting server on", addr)
				if err := app.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
					select {
					case <-stopping:
						//shutdown requested
					default:
						_ = shutdowner.Shutdown()
					}
					println("Failed to start server", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			close(stopping)
			return app.Shutdown()
		},
	})
}
