package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"qris-automation-backend/internal/middleware"
	"qris-automation-backend/internal/modules/payment/model"
	"qris-automation-backend/internal/modules/payment/service"
)

type PaymentEventUploadRequest struct {
	Body struct {
		EventID              string    `json:"event_id" example:"9c3d4a82-3580-4b2a-a9e1-2fb07849c011" doc:"Local UUID from Android"`
		SourcePackage        string    `json:"source_package" example:"com.bca" doc:"Package name of banking app"`
		EventType            string    `json:"event_type" example:"PAYMENT_IN" doc:"Event type"`
		Amount               int64     `json:"amount" example:"50137" doc:"Amount detected in IDR"`
		Currency             string    `json:"currency" example:"IDR" doc:"Currency"`
		TransactionReference *string   `json:"transaction_reference" example:"TRX987261" doc:"Bank transaction reference"`
		OccurredAt           time.Time `json:"occurred_at" doc:"Timestamp from notification"`
		ParserID             string    `json:"parser_id" example:"bca-mobile-v1" doc:"Identifier of parser"`
		ParserVersion        string    `json:"parser_version" example:"1.0.0" doc:"Parser version"`
		Confidence           float64   `json:"confidence" example:"0.95" doc:"Parser confidence score"`
		RawMetadata          any       `json:"raw_metadata,omitempty" doc:"Sanitized metadata for diagnostics"`
	}
}

type PaymentEventResponse struct {
	Body struct {
		Success   bool                `json:"success"`
		Duplicate bool                `json:"duplicate"`
		Data      *model.PaymentEvent `json:"data"`
	}
}

type ListEventsRequest struct {
	Status string `query:"status" doc:"Status: RECEIVED, MATCHED, UNMATCHED, AMBIGUOUS, LATE_PAYMENT_REVIEW, REJECTED, DUPLICATE"`
	Limit  int    `query:"limit" default:"20" doc:"Limit"`
	Offset int    `query:"offset" default:"0" doc:"Offset"`
}

type ListEventsResponse struct {
	Body struct {
		Success bool                 `json:"success"`
		Data    []model.PaymentEvent `json:"data"`
		Total   int64                `json:"total"`
	}
}

type ReviewEventRequest struct {
	ID   string `path:"id" doc:"Payment Event UUID"`
	Body struct {
		Action    string  `json:"action" example:"CONFIRM" doc:"Action: CONFIRM or REJECT"`
		InvoiceID *string `json:"invoice_id" example:"6ba7b810-9dad-11d1-80b4-00c04fd430c8" doc:"Target Invoice UUID if CONFIRM"`
		Reason    string  `json:"reason" example:"Verified manually against bank mutation" doc:"Reason for audit"`
		Notes     *string `json:"notes" doc:"Additional notes"`
	}
}

type StandardResponse struct {
	Body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
}

func RegisterPaymentRoutes(api huma.API, svc service.PaymentService) {
	// Android uploads payment event
	huma.Register(api, huma.Operation{
		OperationID:   "device-upload-payment-event",
		Method:        http.MethodPost,
		Path:          "/internal/payment-events",
		Summary:       "Upload Payment Event",
		Description:   "Receives a detected payment notification event from authenticated Android device.",
		Tags:          []string{"Internal Device API"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, input *PaymentEventUploadRequest) (*PaymentEventResponse, error) {
		devIDVal := ctx.Value(middleware.CtxKeyDeviceID)
		if devIDVal == nil {
			return nil, huma.Error401Unauthorized("Device not authenticated")
		}
		deviceID := devIDVal.(uuid.UUID)

		var rawMetaStr string
		if input.Body.RawMetadata != nil {
			switch v := input.Body.RawMetadata.(type) {
			case string:
				rawMetaStr = v
			default:
				if b, err := json.Marshal(v); err == nil {
					rawMetaStr = string(b)
				}
			}
		}

		evt, isDup, err := svc.IngestEvent(ctx, service.IngestEventInput{
			DeviceID:             deviceID,
			DeviceEventID:        input.Body.EventID,
			SourcePackage:        input.Body.SourcePackage,
			EventType:            input.Body.EventType,
			Amount:               input.Body.Amount,
			Currency:             input.Body.Currency,
			TransactionReference: input.Body.TransactionReference,
			OccurredAt:           input.Body.OccurredAt,
			ParserID:             input.Body.ParserID,
			ParserVersion:        input.Body.ParserVersion,
			Confidence:           input.Body.Confidence,
			RawMetadata:          rawMetaStr,
		})
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		resp := &PaymentEventResponse{}
		resp.Body.Success = true
		resp.Body.Duplicate = isDup
		resp.Body.Data = evt
		return resp, nil
	})

	// Admin list payment events
	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-payment-events",
		Method:        http.MethodGet,
		Path:          "/admin/payment-events",
		Summary:       "List Payment Events",
		Description:   "Lists payment events captured by listeners.",
		Tags:          []string{"Payment Reconciliation"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *ListEventsRequest) (*ListEventsResponse, error) {
		var statusPtr *model.EventProcessingStatus
		if input.Status != "" {
			st := model.EventProcessingStatus(input.Status)
			statusPtr = &st
		}

		events, total, err := svc.ListEvents(ctx, statusPtr, input.Limit, input.Offset)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListEventsResponse{}
		resp.Body.Success = true
		resp.Body.Data = events
		resp.Body.Total = total
		return resp, nil
	})

	// Admin manual review
	huma.Register(api, huma.Operation{
		OperationID:   "admin-review-payment-event",
		Method:        http.MethodPost,
		Path:          "/admin/events/{id}/review",
		Summary:       "Review Payment Event",
		Description:   "Manually confirms an unmatched or ambiguous payment event to an invoice, or rejects it.",
		Tags:          []string{"Payment Reconciliation"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *ReviewEventRequest) (*StandardResponse, error) {
		eventID, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("Invalid event ID")
		}

		var invID *uuid.UUID
		if input.Body.InvoiceID != nil && *input.Body.InvoiceID != "" {
			parsedInv, err := uuid.Parse(*input.Body.InvoiceID)
			if err != nil {
				return nil, huma.Error400BadRequest("Invalid invoice ID")
			}
			invID = &parsedInv
		}

		var reviewerID *uuid.UUID
		if uVal := ctx.Value(middleware.CtxKeyUserID); uVal != nil {
			uID := uVal.(uuid.UUID)
			reviewerID = &uID
		}

		err = svc.ManualReview(ctx, eventID, invID, input.Body.Action, input.Body.Reason, reviewerID, input.Body.Notes)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "Review submitted successfully"
		return resp, nil
	})
}
