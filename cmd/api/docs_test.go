package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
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
