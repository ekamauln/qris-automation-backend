package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	deviceModel "qris-automation-backend/internal/modules/device/model"
	invoiceModel "qris-automation-backend/internal/modules/invoice/model"
	paymentModel "qris-automation-backend/internal/modules/payment/model"
	webhookModel "qris-automation-backend/internal/modules/webhook/model"
)

type DashboardSummary struct {
	TotalInvoicesToday int64 `json:"total_invoices_today"`
	TotalAmountToday   int64 `json:"total_amount_today"`
	PaidInvoicesToday  int64 `json:"paid_invoices_today"`
	PaidAmountToday    int64 `json:"paid_amount_today"`
	PendingInvoices    int64 `json:"pending_invoices"`
	UnmatchedEvents    int64 `json:"unmatched_events"`
	AmbiguousEvents    int64 `json:"ambiguous_events"`
	FailedWebhooks     int64 `json:"failed_webhooks"`
	ActiveDevices      int64 `json:"active_devices"`
}

type DashboardService interface {
	GetSummary(ctx context.Context) (*DashboardSummary, error)
}

type dashboardService struct {
	db *gorm.DB
}

func NewDashboardService(db *gorm.DB) DashboardService {
	return &dashboardService{db: db}
}

func (s *dashboardService) GetSummary(ctx context.Context) (*DashboardSummary, error) {
	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var summary DashboardSummary

	// 1. Total invoices today
	_ = s.db.WithContext(ctx).Model(&invoiceModel.Invoice{}).
		Where("created_at >= ?", startOfDay).
		Count(&summary.TotalInvoicesToday).Error

	// 2. Total amount today
	type SumResult struct {
		Total int64
	}
	var sumResult SumResult
	_ = s.db.WithContext(ctx).Model(&invoiceModel.Invoice{}).
		Select("COALESCE(SUM(total_amount), 0) as total").
		Where("created_at >= ?", startOfDay).
		Scan(&sumResult)
	summary.TotalAmountToday = sumResult.Total

	// 3. Paid today
	_ = s.db.WithContext(ctx).Model(&invoiceModel.Invoice{}).
		Where("status = ? AND paid_at >= ?", invoiceModel.InvoiceStatusPaid, startOfDay).
		Count(&summary.PaidInvoicesToday).Error

	var paidSum SumResult
	_ = s.db.WithContext(ctx).Model(&invoiceModel.Invoice{}).
		Select("COALESCE(SUM(total_amount), 0) as total").
		Where("status = ? AND paid_at >= ?", invoiceModel.InvoiceStatusPaid, startOfDay).
		Scan(&paidSum)
	summary.PaidAmountToday = paidSum.Total

	// 4. Pending invoices
	_ = s.db.WithContext(ctx).Model(&invoiceModel.Invoice{}).
		Where("status = ?", invoiceModel.InvoiceStatusPending).
		Count(&summary.PendingInvoices).Error

	// 5. Unmatched & Ambiguous events
	_ = s.db.WithContext(ctx).Model(&paymentModel.PaymentEvent{}).
		Where("processing_status = ?", paymentModel.ProcessingStatusUnmatched).
		Count(&summary.UnmatchedEvents).Error

	_ = s.db.WithContext(ctx).Model(&paymentModel.PaymentEvent{}).
		Where("processing_status = ?", paymentModel.ProcessingStatusAmbiguous).
		Count(&summary.AmbiguousEvents).Error

	// 6. Failed webhooks
	_ = s.db.WithContext(ctx).Model(&webhookModel.WebhookDelivery{}).
		Where("status IN (?, ?)", webhookModel.DeliveryStatusFailed, webhookModel.DeliveryStatusDead).
		Count(&summary.FailedWebhooks).Error

	// 7. Active devices
	_ = s.db.WithContext(ctx).Model(&deviceModel.AndroidDevice{}).
		Where("status = ?", deviceModel.DeviceStatusActive).
		Count(&summary.ActiveDevices).Error

	return &summary, nil
}
