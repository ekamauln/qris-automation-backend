package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"qris-automation-backend/internal/config"
	"qris-automation-backend/internal/database"
	invoiceRepo "qris-automation-backend/internal/modules/invoice/repository"
	invoiceService "qris-automation-backend/internal/modules/invoice/service"
	paymentRepo "qris-automation-backend/internal/modules/payment/repository"
	paymentService "qris-automation-backend/internal/modules/payment/service"
	qrisRepo "qris-automation-backend/internal/modules/qris/repository"
	webhookRepo "qris-automation-backend/internal/modules/webhook/repository"
	webhookService "qris-automation-backend/internal/modules/webhook/service"
	"qris-automation-backend/internal/workers"
)

func main() {
	log.Println("==================================================")
	log.Println("     QRIS AUTOMATION BACKEND - WORKER DAEMON      ")
	log.Println("==================================================")

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Connect to Database
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("[Worker] Database connection failed: %v", err)
	}

	// 3. Initialize Repositories
	qrisR := qrisRepo.NewQRISRepository(db)
	invoiceR := invoiceRepo.NewInvoiceRepository(db)
	webhookR := webhookRepo.NewWebhookRepository(db)
	paymentR := paymentRepo.NewPaymentRepository(db)

	// 4. Initialize Services
	invoiceSvc := invoiceService.NewInvoiceService(invoiceR, qrisR, cfg)
	webhookSvc := webhookService.NewWebhookService(webhookR, cfg)
	paymentSvc := paymentService.NewPaymentService(paymentR, webhookSvc)

	// 5. Initialize Worker Manager
	workerManager := workers.NewWorkerManager(cfg, invoiceSvc, paymentSvc, webhookSvc)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("[Worker] Shutdown signal received, stopping...")
		cancel()
	}()

	log.Printf("[Worker] Starting daemon workers (Expiry: %ds, Matching: %ds, Webhook: %ds)...\n",
		cfg.Worker.ExpiryIntervalSeconds,
		cfg.Worker.MatchingIntervalSeconds,
		cfg.Worker.WebhookIntervalSeconds,
	)

	workerManager.Start(ctx)

	log.Println("[Worker] Daemon exited cleanly")
}
