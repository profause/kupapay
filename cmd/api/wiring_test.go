package main

import (
	"testing"

	fibfx "github.com/profause/kupapay/internal/fx"
	uberfx "go.uber.org/fx"
)

// TestApplicationDependencyGraphIsValid builds the fx graph without running
// constructors, so a missing or conflicting dependency fails CI instead of the
// first server start.
func TestApplicationDependencyGraphIsValid(t *testing.T) {
	if err := uberfx.ValidateApp(
		fibfx.AppModule,
		uberfx.Provide(registerRoutes),
		uberfx.Invoke(startServer),
	); err != nil {
		t.Fatalf("fx.ValidateApp() error = %v", err)
	}
}
