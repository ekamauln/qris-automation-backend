package workers

import (
	"context"
	"log"
	"time"

	"qris-automation-backend/internal/config"
	invoiceService "qris-automation-backend/internal/modules/invoice/service"
	paymentService "qris-automation-backend/internal/modules/payment/service"
	webhookService "qris-automation-backend/internal/modules/webhook/service"
)

type WorkerManager struct {
	cfg        *config.Config
	invoiceSvc invoiceService.InvoiceService
	paymentSvc paymentService.PaymentService
	webhookSvc webhookService.WebhookService
	stopChan   chan struct{}
}

func NewWorkerManager(
	cfg *config.Config,
	invoiceSvc invoiceService.InvoiceService,
	paymentSvc paymentService.PaymentService,
	webhookSvc webhookService.WebhookService,
) *WorkerManager {
	return &WorkerManager{
		cfg:        cfg,
		invoiceSvc: invoiceSvc,
		paymentSvc: paymentSvc,
		webhookSvc: webhookSvc,
		stopChan:   make(chan struct{}),
	}
}

func (m *WorkerManager) Start(ctx context.Context) {
	log.Println("[Workers] Starting background workers...")

	go m.startExpiryWorker(ctx)
	go m.startMatchingWorker(ctx)
	go m.startWebhookWorker(ctx)

	<-ctx.Done()
	log.Println("[Workers] Stopping background workers gracefully...")
	close(m.stopChan)
}

func (m *WorkerManager) startExpiryWorker(ctx context.Context) {
	interval := time.Duration(m.cfg.Worker.ExpiryIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 10 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.runExpiryCycle(ctx)
		}
	}
}

func (m *WorkerManager) runExpiryCycle(ctx context.Context) {
	expiredInvoices, err := m.invoiceSvc.GetExpiredPendingInvoices(ctx, 100)
	if err != nil {
		log.Printf("[Workers:Expiry] Error fetching expired invoices: %v\n", err)
		return
	}

	for _, inv := range expiredInvoices {
		if err := m.invoiceSvc.ExpireInvoice(ctx, inv.ID); err != nil {
			log.Printf("[Workers:Expiry] Failed to expire invoice %s: %v\n", inv.InvoiceNumber, err)
			continue
		}
		log.Printf("[Workers:Expiry] Invoice %s has expired\n", inv.InvoiceNumber)

		// Trigger webhook
		_ = m.webhookSvc.EnqueueInvoiceEvent(ctx, inv.ID, "invoice.expired", map[string]interface{}{
			"invoice_id":     inv.ID,
			"invoice_number": inv.InvoiceNumber,
			"external_id":    inv.ExternalID,
			"status":         "EXPIRED",
			"expired_at":     inv.ExpiredAt,
		})
	}
}

func (m *WorkerManager) startMatchingWorker(ctx context.Context) {
	interval := time.Duration(m.cfg.Worker.MatchingIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			n, err := m.paymentSvc.ProcessPendingEvents(ctx, 50)
			if err != nil {
				log.Printf("[Workers:Matching] Error processing pending events: %v\n", err)
			} else if n > 0 {
				log.Printf("[Workers:Matching] Processed %d pending events\n", n)
			}
		}
	}
}

func (m *WorkerManager) startWebhookWorker(ctx context.Context) {
	interval := time.Duration(m.cfg.Worker.WebhookIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			n, err := m.webhookSvc.ProcessPendingDeliveries(ctx, 20)
			if err != nil {
				log.Printf("[Workers:Webhook] Error processing deliveries: %v\n", err)
			} else if n > 0 {
				log.Printf("[Workers:Webhook] Delivered %d webhook callbacks\n", n)
			}
		}
	}
}
