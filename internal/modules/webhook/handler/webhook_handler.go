package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/webhook/model"
	"qris-automation-backend/internal/modules/webhook/service"
)

type RegisterWebhookRequest struct {
	Body struct {
		URL    string `json:"url" example:"https://myshop.com/api/payment-webhook" doc:"Target webhook callback URL"`
		Events string `json:"events" example:"payment.success,invoice.expired" doc:"Events to listen to, or 'all'"`
	}
}

type CreatedWebhookEndpoint struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	Secret    string    `json:"secret"`
	Events    string    `json:"events"`
	IsActive  bool      `json:"is_active"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type RegisterWebhookResponse struct {
	Body struct {
		Success bool                    `json:"success"`
		Data    *CreatedWebhookEndpoint `json:"data"`
		Secret  string                  `json:"secret" doc:"HMAC secret shown only once"`
	}
}

type ListWebhooksResponse struct {
	Body struct {
		Success bool                    `json:"success"`
		Data    []model.WebhookEndpoint `json:"data"`
	}
}

type WebhookIDParam struct {
	ID string `path:"id" doc:"Webhook Endpoint UUID"`
}

type ListDeliveriesRequest struct {
	Limit  int `query:"limit" default:"20" doc:"Limit"`
	Offset int `query:"offset" default:"0" doc:"Offset"`
}

type ListDeliveriesResponse struct {
	Body struct {
		Success bool                    `json:"success"`
		Data    []model.WebhookDelivery `json:"data"`
		Total   int64                   `json:"total"`
	}
}

type StandardResponse struct {
	Body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
}

func RegisterWebhookRoutes(api huma.API, svc service.WebhookService) {
	huma.Register(api, huma.Operation{
		OperationID:   "admin-register-webhook",
		Method:        http.MethodPost,
		Path:          "/admin/webhooks",
		Summary:       "Register Webhook Endpoint",
		Description:   "Registers a callback URL for payment and invoice status change notifications.",
		Tags:          []string{"Webhooks"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *RegisterWebhookRequest) (*RegisterWebhookResponse, error) {
		endpoint, secret, err := svc.RegisterEndpoint(ctx, input.Body.URL, input.Body.Events)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		resp := &RegisterWebhookResponse{}
		resp.Body.Success = true
		resp.Body.Data = &CreatedWebhookEndpoint{
			ID:        endpoint.ID,
			URL:       endpoint.URL,
			Secret:    secret,
			Events:    endpoint.Events,
			IsActive:  endpoint.IsActive,
			CreatedAt: endpoint.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: endpoint.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		resp.Body.Secret = secret
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-webhooks",
		Method:        http.MethodGet,
		Path:          "/admin/webhooks",
		Summary:       "List Webhook Endpoints",
		Description:   "Lists registered webhook endpoints.",
		Tags:          []string{"Webhooks"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*ListWebhooksResponse, error) {
		list, err := svc.ListEndpoints(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListWebhooksResponse{}
		resp.Body.Success = true
		resp.Body.Data = list
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-delete-webhook",
		Method:        http.MethodDelete,
		Path:          "/admin/webhooks/{id}",
		Summary:       "Delete Webhook Endpoint",
		Description:   "Deletes a registered webhook endpoint.",
		Tags:          []string{"Webhooks"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *WebhookIDParam) (*StandardResponse, error) {
		epID, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("Invalid webhook ID")
		}

		if err := svc.DeleteEndpoint(ctx, epID); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "Webhook deleted successfully"
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-webhook-deliveries",
		Method:        http.MethodGet,
		Path:          "/admin/webhooks/deliveries",
		Summary:       "List Webhook Deliveries",
		Description:   "Returns the audit delivery log of webhooks including attempts and errors.",
		Tags:          []string{"Webhooks"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *ListDeliveriesRequest) (*ListDeliveriesResponse, error) {
		deliveries, total, err := svc.ListDeliveries(ctx, input.Limit, input.Offset)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListDeliveriesResponse{}
		resp.Body.Success = true
		resp.Body.Data = deliveries
		resp.Body.Total = total
		return resp, nil
	})
}
