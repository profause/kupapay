package docs

import _ "embed"

// OpenAPI is the generated OpenAPI 3 document served at /docs/openapi.json.
// It is produced from the swag-generated Swagger 2.0 document by cmd/openapi;
// regenerate both with `task swagger`.
//
//go:embed openapi.json
var OpenAPI []byte
