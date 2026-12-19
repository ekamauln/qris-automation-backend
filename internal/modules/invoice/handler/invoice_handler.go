package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"qris-automation-backend/internal/modules/invoice/model"
	"qris-automation-backend/internal/modules/invoice/service"
)

type CreateInvoiceRequest struct {
	IdempotencyKey string `header:"Idempotency-Key" doc:"Optional idempotency key to prevent double creation"`
	Body           struct {
		ExternalID   string `json:"external_id" example:"ORDER-12345" doc:"Merchant reference ID"`
		Amount       int64  `json:"amount" example:"50000" doc:"Base nominal in IDR"`
		Description  string `json:"description" example:"Payment for Order #12345" doc:"Invoice notes"`
		ExpiresInSec int    `json:"expires_in" example:"900" doc:"Expiry duration in seconds (default 900)"`
	}
}

type InvoiceResponse struct {
	Body struct {
		Success bool           `json:"success"`
		Data    *model.Invoice `json:"data"`
	}
}

type InvoiceStatusResponse struct {
	Body struct {
		Success bool `json:"success"`
		Data    struct {
			ID            string              `json:"id"`
			InvoiceNumber string              `json:"invoice_number"`
			Status        model.InvoiceStatus `json:"status"`
			TotalAmount   int64               `json:"total_amount"`
			PaidAt        *string             `json:"paid_at,omitempty"`
			ExpiredAt     string              `json:"expired_at"`
		} `json:"data"`
	}
}

type InvoiceIDParam struct {
	ID string `path:"id" doc:"Invoice UUID or Invoice Number"`
}

type ListInvoicesRequest struct {
	Status string `query:"status" doc:"Filter status: PENDING, PAID, EXPIRED, CANCELLED, LATE_PAYMENT_REVIEW"`
	Limit  int    `query:"limit" default:"20" doc:"Number of items per page"`
	Offset int    `query:"offset" default:"0" doc:"Offset"`
}

type ListInvoicesResponse struct {
	Body struct {
		Success bool            `json:"success"`
		Data    []model.Invoice `json:"data"`
		Total   int64           `json:"total"`
	}
}

func RegisterInvoiceRoutes(api huma.API, svc service.InvoiceService) {
	// Create invoice (Public API)
	huma.Register(api, huma.Operation{
		OperationID:   "public-create-invoice",
		Method:        http.MethodPost,
		Path:          "/api/v1/invoices",
		Summary:       "Create Invoice",
		Description:   "Generates an invoice and reserves a unique payment nominal code atomically.",
		Tags:          []string{"Invoices"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *CreateInvoiceRequest) (*InvoiceResponse, error) {
		inv, err := svc.CreateInvoice(ctx, service.CreateInvoiceInput{
			ExternalID:     input.Body.ExternalID,
			Amount:         input.Body.Amount,
			Description:    input.Body.Description,
			ExpiresInSec:   input.Body.ExpiresInSec,
			IdempotencyKey: input.IdempotencyKey,
		})
		if err != nil {
			if err == service.ErrNoUniqueAmountAvailable {
				return nil, huma.Error409Conflict("No unique payment amount is currently available")
			}
			if err == service.ErrInvalidInvoiceAmount {
				return nil, huma.Error400BadRequest("Amount must be greater than zero")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &InvoiceResponse{}
		resp.Body.Success = true
		resp.Body.Data = inv
		return resp, nil
	})

	// Get invoice details
	huma.Register(api, huma.Operation{
		OperationID:   "public-get-invoice",
		Method:        http.MethodGet,
		Path:          "/api/v1/invoices/{id}",
		Summary:       "Get Invoice Detail",
		Description:   "Retrieves invoice details by UUID or invoice number.",
		Tags:          []string{"Invoices"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *InvoiceIDParam) (*InvoiceResponse, error) {
		inv, err := svc.GetInvoice(ctx, input.ID)
		if err != nil {
			return nil, huma.Error404NotFound("Invoice not found")
		}

		resp := &InvoiceResponse{}
		resp.Body.Success = true
		resp.Body.Data = inv
		return resp, nil
	})

	// Get invoice status
	huma.Register(api, huma.Operation{
		OperationID:   "public-get-invoice-status",
		Method:        http.MethodGet,
		Path:          "/api/v1/invoices/{id}/status",
		Summary:       "Get Invoice Status",
		Description:   "Lightweight status check for polling payment status.",
		Tags:          []string{"Invoices"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *InvoiceIDParam) (*InvoiceStatusResponse, error) {
		inv, err := svc.GetInvoice(ctx, input.ID)
		if err != nil {
			return nil, huma.Error404NotFound("Invoice not found")
		}

		resp := &InvoiceStatusResponse{}
		resp.Body.Success = true
		resp.Body.Data.ID = inv.ID.String()
		resp.Body.Data.InvoiceNumber = inv.InvoiceNumber
		resp.Body.Data.Status = inv.Status
		resp.Body.Data.TotalAmount = inv.TotalAmount
		resp.Body.Data.ExpiredAt = inv.ExpiredAt.Format("2006-01-02T15:04:05Z07:00")
		if inv.PaidAt != nil {
			paidStr := inv.PaidAt.Format("2006-01-02T15:04:05Z07:00")
			resp.Body.Data.PaidAt = &paidStr
		}
		return resp, nil
	})

	// Cancel invoice
	huma.Register(api, huma.Operation{
		OperationID:   "public-cancel-invoice",
		Method:        http.MethodPost,
		Path:          "/api/v1/invoices/{id}/cancel",
		Summary:       "Cancel Invoice",
		Description:   "Cancels an active pending invoice and releases its unique code reservation.",
		Tags:          []string{"Invoices"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *InvoiceIDParam) (*InvoiceResponse, error) {
		inv, err := svc.CancelInvoice(ctx, input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		resp := &InvoiceResponse{}
		resp.Body.Success = true
		resp.Body.Data = inv
		return resp, nil
	})

	// List transactions (public)
	huma.Register(api, huma.Operation{
		OperationID:   "public-list-transactions",
		Method:        http.MethodGet,
		Path:          "/api/v1/transactions",
		Summary:       "List Transactions",
		Description:   "Returns invoices / transaction history with pagination.",
		Tags:          []string{"Public API"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *ListInvoicesRequest) (*ListInvoicesResponse, error) {
		var statusPtr *model.InvoiceStatus
		if input.Status != "" {
			st := model.InvoiceStatus(input.Status)
			statusPtr = &st
		}

		invoices, total, err := svc.ListInvoices(ctx, statusPtr, input.Limit, input.Offset)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListInvoicesResponse{}
		resp.Body.Success = true
		resp.Body.Data = invoices
		resp.Body.Total = total
		return resp, nil
	})

	// Admin list invoices
	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-invoices",
		Method:        http.MethodGet,
		Path:          "/admin/invoices",
		Summary:       "Admin List Invoices",
		Description:   "Full listing of invoices for administrative dashboard.",
		Tags:          []string{"Invoices"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *ListInvoicesRequest) (*ListInvoicesResponse, error) {
		var statusPtr *model.InvoiceStatus
		if input.Status != "" {
			st := model.InvoiceStatus(input.Status)
			statusPtr = &st
		}

		invoices, total, err := svc.ListInvoices(ctx, statusPtr, input.Limit, input.Offset)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListInvoicesResponse{}
		resp.Body.Success = true
		resp.Body.Data = invoices
		resp.Body.Total = total
		return resp, nil
	})
}
