package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/profause/kupapay/docs"
)

func TestSwaggerDocIsServed(t *testing.T) {
	app := fiber.New()
	app.Get("/docs/*", swaggo.HandlerDefault)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/docs/doc.json", nil))
	if err != nil {
		t.Fatalf("request /docs/doc.json: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET /docs/doc.json = %d, want %d: %s", resp.StatusCode, fiber.StatusOK, body)
	}

	var doc struct {
		Swagger string `json:"swagger"`
		Info    struct {
			Title string `json:"title"`
		} `json:"info"`
		Paths map[string]any `json:"paths"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("decode /docs/doc.json: %v", err)
	}
	if doc.Swagger != "2.0" {
		t.Errorf("swagger = %q, want %q", doc.Swagger, "2.0")
	}
	if doc.Info.Title != "KupaPay API" {
		t.Errorf("info.title = %q, want %q", doc.Info.Title, "KupaPay API")
	}
	if len(doc.Paths) == 0 {
		t.Error("doc.json has no paths; the generated spec was not registered")
	}
	for _, path := range []string{"/api/v1/rates", "/api/v1/rates/exchange"} {
		if _, ok := doc.Paths[path]; !ok {
			t.Errorf("doc.json is missing %s; regenerate docs with `task swagger`", path)
		}
	}

	indexResp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/docs/index.html", nil))
	if err != nil {
		t.Fatalf("request /docs/index.html: %v", err)
	}
	defer indexResp.Body.Close()
	if indexResp.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /docs/index.html = %d, want %d", indexResp.StatusCode, fiber.StatusOK)
	}
	indexBody, _ := io.ReadAll(indexResp.Body)
	if !bytes.Contains(indexBody, []byte("/docs/doc.json")) {
		t.Errorf("index.html does not point at /docs/doc.json: %s", indexBody)
	}
}

func TestOpenAPIDocumentIsServed(t *testing.T) {
	app := fiber.New()
	app.Get("/docs/openapi.json", openAPIDocument)
	app.Get("/docs/*", swaggo.New(swaggo.Config{Title: "KupaPay API", URL: "/docs/openapi.json"}))

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/docs/openapi.json", nil))
	if err != nil {
		t.Fatalf("request /docs/openapi.json: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET /docs/openapi.json = %d, want %d: %s", resp.StatusCode, fiber.StatusOK, body)
	}
	if contentType := resp.Header.Get(fiber.HeaderContentType); !strings.Contains(contentType, "application/json") {
		t.Errorf("content type = %q, want application/json", contentType)
	}

	var doc struct {
		OpenAPI string         `json:"openapi"`
		Paths   map[string]any `json:"paths"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("decode /docs/openapi.json: %v", err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") {
		t.Errorf("openapi = %q, want an OpenAPI 3 document", doc.OpenAPI)
	}
	for _, path := range []string{"/api/v1/payment/transfers", "/api/v1/payment/instruction"} {
		if _, ok := doc.Paths[path]; !ok {
			t.Errorf("openapi.json is missing %s; regenerate docs with `task swagger`", path)
		}
	}

	indexResp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/docs/index.html", nil))
	if err != nil {
		t.Fatalf("request /docs/index.html: %v", err)
	}
	defer indexResp.Body.Close()
	indexBody, _ := io.ReadAll(indexResp.Body)
	if !bytes.Contains(indexBody, []byte("/docs/openapi.json")) {
		t.Errorf("swagger UI does not point at /docs/openapi.json: %s", indexBody)
	}
}

func TestEmbeddedOpenAPIDocumentIsValid(t *testing.T) {
	spec, err := openapi3.NewLoader().LoadFromData(docs.OpenAPI)
	if err != nil {
		t.Fatalf("load embedded OpenAPI document: %v", err)
	}
	if err := spec.Validate(context.Background()); err != nil {
		t.Fatalf("embedded OpenAPI document is invalid: %v", err)
	}

	for _, path := range []string{
		"/api/v1/payment/transfers",
		"/api/v1/payment/instruction",
		"/api/v1/quotes",
	} {
		if spec.Paths.Find(path) == nil {
			t.Errorf("embedded OpenAPI document is missing %s", path)
		}
	}
	if spec.Components == nil {
		t.Fatal("embedded OpenAPI document has no components")
	}
	for _, scheme := range []string{"ApiKeyAuth", "BearerAuth"} {
		if spec.Components.SecuritySchemes[scheme] == nil {
			t.Errorf("embedded OpenAPI document is missing the %s security scheme", scheme)
		}
	}
}
