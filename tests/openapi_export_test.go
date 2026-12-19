package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	authHandler "qris-automation-backend/internal/modules/auth/handler"
	dashboardHandler "qris-automation-backend/internal/modules/dashboard/handler"
	deviceHandler "qris-automation-backend/internal/modules/device/handler"
	invoiceHandler "qris-automation-backend/internal/modules/invoice/handler"
	paymentHandler "qris-automation-backend/internal/modules/payment/handler"
	qrisHandler "qris-automation-backend/internal/modules/qris/handler"
	webhookHandler "qris-automation-backend/internal/modules/webhook/handler"
	"qris-automation-backend/internal/platform/docserver"
)

func TestExportOpenAPIDocumentation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	humaConfig := huma.DefaultConfig("Anuku QRIS Automation API", "1.0.0")
	humaConfig.DocsPath = ""
	humaConfig.Info.Description = "Automated static QRIS payment reconciliation backend with unique payment nominal allocation, Android notification event ingestion, and webhook callbacks."

	api := humagin.New(r, humaConfig)

	// Register all handlers with nil/mock services for spec generation
	authHandler.RegisterAuthRoutes(api, nil)
	qrisHandler.RegisterQRISRoutes(api, nil)
	deviceHandler.RegisterDeviceRoutes(api, nil)
	invoiceHandler.RegisterInvoiceRoutes(api, nil)
	paymentHandler.RegisterPaymentRoutes(api, nil)
	webhookHandler.RegisterWebhookRoutes(api, nil)
	dashboardHandler.RegisterDashboardRoutes(api, nil)

	docsDir := filepath.Join("..", "docs")
	err := docserver.ExportAndRegisterDocs(r, api, docsDir)
	if err != nil {
		t.Fatalf("failed to export docs: %v", err)
	}

	// Verify openapi.json exists and is not empty
	jsonPath := filepath.Join(docsDir, "openapi.json")
	stat, err := os.Stat(jsonPath)
	if err != nil {
		t.Fatalf("openapi.json was not created: %v", err)
	}
	if stat.Size() == 0 {
		t.Fatalf("openapi.json is empty")
	}

	// Verify openapi.yaml exists
	yamlPath := filepath.Join(docsDir, "openapi.yaml")
	statY, err := os.Stat(yamlPath)
	if err != nil {
		t.Fatalf("openapi.yaml was not created: %v", err)
	}
	if statY.Size() == 0 {
		t.Fatalf("openapi.yaml is empty")
	}

	t.Logf("OpenAPI generated successfully! JSON size: %d bytes, YAML size: %d bytes", stat.Size(), statY.Size())
}
