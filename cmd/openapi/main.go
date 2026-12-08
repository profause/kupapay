// Command openapi converts the swag-generated Swagger 2.0 document into an
// OpenAPI 3.0 document. It runs after `swag init` (see the Taskfile swagger
// task and the go:generate directive in cmd/api/main.go).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "openapi:", err)
		os.Exit(1)
	}
}

func run() error {
	in := flag.String("in", "docs/swagger.json", "Swagger 2.0 document to convert (relative to the module root)")
	out := flag.String("out", "docs/openapi.json", "where to write the OpenAPI 3 document (relative to the module root)")
	flag.Parse()

	root, err := moduleRoot()
	if err != nil {
		return err
	}
	inPath := resolve(root, *in)
	outPath := resolve(root, *out)

	data, err := os.ReadFile(inPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", inPath, err)
	}

	var doc2 openapi2.T
	if err := json.Unmarshal(data, &doc2); err != nil {
		return fmt.Errorf("decode %s: %w", inPath, err)
	}

	doc3, err := openapi2conv.ToV3(&doc2)
	if err != nil {
		return fmt.Errorf("convert to OpenAPI 3: %w", err)
	}
	if err := doc3.Validate(context.Background()); err != nil {
		return fmt.Errorf("validate OpenAPI 3 document: %w", err)
	}

	encoded, err := json.MarshalIndent(doc3, "", "    ")
	if err != nil {
		return fmt.Errorf("encode OpenAPI 3 document: %w", err)
	}
	encoded = append(encoded, '\n')

	if err := os.WriteFile(outPath, encoded, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	fmt.Printf("openapi: wrote %s\n", outPath)
	return nil
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found above the working directory")
		}
		dir = parent
	}
}

func resolve(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}
