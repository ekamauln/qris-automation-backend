package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"qris-automation-backend/internal/config"
	"qris-automation-backend/internal/database"
	"qris-automation-backend/internal/middleware"
	authHandler "qris-automation-backend/internal/modules/auth/handler"
	authRepo "qris-automation-backend/internal/modules/auth/repository"
	authService "qris-automation-backend/internal/modules/auth/service"
	dashboardHandler "qris-automation-backend/internal/modules/dashboard/handler"
	dashboardService "qris-automation-backend/internal/modules/dashboard/service"
	deviceHandler "qris-automation-backend/internal/modules/device/handler"
	deviceRepo "qris-automation-backend/internal/modules/device/repository"
	deviceService "qris-automation-backend/internal/modules/device/service"
	invoiceHandler "qris-automation-backend/internal/modules/invoice/handler"
	invoiceRepo "qris-automation-backend/internal/modules/invoice/repository"
	invoiceService "qris-automation-backend/internal/modules/invoice/service"
	paymentHandler "qris-automation-backend/internal/modules/payment/handler"
	paymentRepo "qris-automation-backend/internal/modules/payment/repository"
	paymentService "qris-automation-backend/internal/modules/payment/service"
	qrisHandler "qris-automation-backend/internal/modules/qris/handler"
	qrisRepo "qris-automation-backend/internal/modules/qris/repository"
	qrisService "qris-automation-backend/internal/modules/qris/service"
	webhookHandler "qris-automation-backend/internal/modules/webhook/handler"
	webhookRepo "qris-automation-backend/internal/modules/webhook/repository"
	webhookService "qris-automation-backend/internal/modules/webhook/service"
	"qris-automation-backend/internal/platform/casbin"
	"qris-automation-backend/internal/platform/docserver"
	"qris-automation-backend/internal/platform/jwt"
	"qris-automation-backend/internal/platform/storage"
)

func main() {
	log.Println("==================================================")
	log.Println("       QRIS AUTOMATION BACKEND - API SERVER       ")
	log.Println("==================================================")

	// 1. Load Configuration
	cfg := config.LoadConfig()

	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 2. Initialize Database & Run Migrations
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("[Main] Database connection failed: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("[Main] Database migration failed: %v", err)
	}

	if err := database.SeedInitialData(db, cfg); err != nil {
		log.Fatalf("[Main] Database initial seed failed: %v", err)
	}

	// 3. Initialize Platform Infrastructure
	jwtMgr := jwt.NewTokenManager(cfg.App.JWTSecret)

	qrisStorage, err := storage.NewLocalStorage(cfg.App.StorageDir)
	if err != nil {
		log.Fatalf("[Main] Failed to initialize storage: %v", err)
	}

	casbinEnforcer, err := casbin.NewCasbinEnforcer()
	if err != nil {
		log.Fatalf("[Main] Failed to initialize Casbin: %v", err)
	}

	// 4. Initialize Repositories
	authR := authRepo.NewAuthRepository(db)
	qrisR := qrisRepo.NewQRISRepository(db)
	deviceR := deviceRepo.NewDeviceRepository(db)
	invoiceR := invoiceRepo.NewInvoiceRepository(db)
	webhookR := webhookRepo.NewWebhookRepository(db)
	paymentR := paymentRepo.NewPaymentRepository(db)

	// 5. Initialize Services
	authSvc := authService.NewAuthService(authR, jwtMgr)
	qrisSvc := qrisService.NewQRISService(qrisR, qrisStorage)
	deviceSvc := deviceService.NewDeviceService(deviceR)
	invoiceSvc := invoiceService.NewInvoiceService(invoiceR, qrisR, cfg)
	webhookSvc := webhookService.NewWebhookService(webhookR, cfg)
	paymentSvc := paymentService.NewPaymentService(paymentR, webhookSvc)
	dashboardSvc := dashboardService.NewDashboardService(db)

	// 6. Initialize Gin Engine
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.AuthMiddleware(db, jwtMgr))
	r.Use(middleware.CasbinMiddleware(casbinEnforcer))

	// Health check route
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"app":     cfg.App.Name,
			"version": cfg.App.Version,
			"time":    time.Now().UTC(),
		})
	})

	// Static QRIS image file serving
	r.GET("/qris/image/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		filePath := qrisStorage.GetFilePath(filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
			return
		}
		c.File(filePath)
	})

	// 7. Initialize Huma v2 with OpenAPI Configuration
	humaConfig := huma.DefaultConfig("Anuku QRIS Automation API", cfg.App.Version)
	humaConfig.DocsPath = "" // We customize Scalar UI documentation at /docs
	humaConfig.Info.Description = "Automated static QRIS payment reconciliation backend with unique payment nominal allocation, Android notification event ingestion, and webhook callbacks."

	api := humagin.New(r, humaConfig)

	// 8. Register Huma Handlers
	authHandler.RegisterAuthRoutes(api, authSvc)
	qrisHandler.RegisterQRISRoutes(api, qrisSvc)
	deviceHandler.RegisterDeviceRoutes(api, deviceSvc)
	invoiceHandler.RegisterInvoiceRoutes(api, invoiceSvc)
	paymentHandler.RegisterPaymentRoutes(api, paymentSvc)
	webhookHandler.RegisterWebhookRoutes(api, webhookSvc)
	dashboardHandler.RegisterDashboardRoutes(api, dashboardSvc)

	// 9. Export OpenAPI Spec & Register Scalar UI at /docs
	docsDir := "./docs"
	if err := docserver.ExportAndRegisterDocs(r, api, docsDir); err != nil {
		log.Printf("[Main] Warning: failed to export OpenAPI docs: %v\n", err)
	}

	// 10. Start Server with Graceful Shutdown
	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("[Main] Server listening on port %s (Base URL: %s)\n", cfg.App.Port, cfg.App.BaseURL)
		log.Printf("[Main] Interactive Scalar API Documentation available at: %s/docs\n", cfg.App.BaseURL)
		log.Printf("[Main] OpenAPI JSON specification available at: %s/docs/openapi.json\n", cfg.App.BaseURL)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[Main] Server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[Main] Shutting down API server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[Main] Server forced to shutdown: %v", err)
	}

	log.Println("[Main] API server exited cleanly")
}
