package docserver

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// ExportAndRegisterDocs exports OpenAPI spec to the docs/ directory and mounts the Scalar UI route
func ExportAndRegisterDocs(r *gin.Engine, api huma.API, docsDir string) error {
	// 1. Get OpenAPI specification object from Huma
	openAPISpec := api.OpenAPI()

	// Marshal to JSON
	jsonBytes, err := json.MarshalIndent(openAPISpec, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal openapi to json: %w", err)
	}

	// Marshal to YAML
	yamlBytes, err := yaml.Marshal(openAPISpec)
	if err != nil {
		return fmt.Errorf("failed to marshal openapi to yaml: %w", err)
	}

	// 2. Ensure docs directory exists and write files
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		return fmt.Errorf("failed to create docs directory: %w", err)
	}

	jsonPath := filepath.Join(docsDir, "openapi.json")
	if err := os.WriteFile(jsonPath, jsonBytes, 0644); err != nil {
		return fmt.Errorf("failed to write openapi.json: %w", err)
	}

	yamlPath := filepath.Join(docsDir, "openapi.yaml")
	if err := os.WriteFile(yamlPath, yamlBytes, 0644); err != nil {
		return fmt.Errorf("failed to write openapi.yaml: %w", err)
	}

	log.Printf("[Docs] OpenAPI spec exported successfully to %s and %s\n", jsonPath, yamlPath)

	// 3. Register route to serve OpenAPI JSON spec
	r.GET("/docs/openapi.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", jsonBytes)
	})

	r.GET("/docs/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/x-yaml", yamlBytes)
	})

	// 4. Register route for Scalar API reference documentation
	scalarHTML := `<!doctype html>
<html>
  <head>
    <title>Anuku QRIS Automation - API Reference</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <style>
      body {
        margin: 0;
        padding: 0;
      }
    </style>
  </head>
  <body>
    <script
      id="api-reference"
      data-url="/docs/openapi.json">
    </script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`

	r.GET("/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(scalarHTML))
	})

	r.GET("/docs/scalar", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(scalarHTML))
	})

	return nil
}
