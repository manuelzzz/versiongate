// Package docs embeds VersionGate's OpenAPI specification so the HTTP
// server can serve /openapi.yaml and /swagger directly from the single
// source of truth in docs/public/openapi.yaml.
package docs

import _ "embed"

//go:embed public/openapi.yaml
var OpenAPIYAML []byte
