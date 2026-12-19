package handler

import (
	"context"
	"encoding/base64"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/qris/model"
	"qris-automation-backend/internal/modules/qris/service"
)

type CreateQRISRequest struct {
	Body struct {
		Name          string `json:"name" example:"BCA Static QRIS" doc:"Display name"`
		MerchantLabel string `json:"merchant_label" example:"Toko Maju Jaya" doc:"Merchant name shown on QR"`
		NMID          string `json:"nmid" example:"ID1020000000000" doc:"National Merchant ID"`
		QRPayload     string `json:"qr_payload" example:"00020101021126590014ID.LINKAJA.WWW..." doc:"Raw EMV QR string"`
		ImageBase64   string `json:"image_base64" doc:"Base64-encoded QR image file"`
		ImageExt      string `json:"image_ext" example:".png" doc:"Extension (.png or .jpg)"`
	}
}

type QRISResponse struct {
	Body struct {
		Success bool               `json:"success"`
		Data    *model.QRISProfile `json:"data"`
	}
}

type ListQRISResponse struct {
	Body struct {
		Success bool                `json:"success"`
		Data    []model.QRISProfile `json:"data"`
	}
}

type QRISIDParam struct {
	ID string `path:"id" doc:"QRIS Profile UUID"`
}

type StandardResponse struct {
	Body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
}

func RegisterQRISRoutes(api huma.API, svc service.QRISService) {
	huma.Register(api, huma.Operation{
		OperationID:   "admin-create-qris",
		Method:        http.MethodPost,
		Path:          "/admin/qris",
		Summary:       "Create QRIS Profile",
		Description:   "Registers a new static QRIS profile with optional base64 QR image.",
		Tags:          []string{"QRIS Profile"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *CreateQRISRequest) (*QRISResponse, error) {
		var imgBytes []byte
		if input.Body.ImageBase64 != "" {
			var err error
			imgBytes, err = base64.StdEncoding.DecodeString(input.Body.ImageBase64)
			if err != nil {
				return nil, huma.Error400BadRequest("Invalid image base64 encoding")
			}
		}

		profile, err := svc.CreateProfile(
			ctx,
			input.Body.Name,
			input.Body.MerchantLabel,
			input.Body.NMID,
			input.Body.QRPayload,
			imgBytes,
			input.Body.ImageExt,
		)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &QRISResponse{}
		resp.Body.Success = true
		resp.Body.Data = profile
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-qris",
		Method:        http.MethodGet,
		Path:          "/admin/qris",
		Summary:       "List QRIS Profiles",
		Description:   "Retrieves all registered QRIS profiles.",
		Tags:          []string{"QRIS Profile"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*ListQRISResponse, error) {
		list, err := svc.ListProfiles(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListQRISResponse{}
		resp.Body.Success = true
		resp.Body.Data = list
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-activate-qris",
		Method:        http.MethodPut,
		Path:          "/admin/qris/{id}/activate",
		Summary:       "Activate QRIS Profile",
		Description:   "Sets the specified QRIS profile as the active one for invoice generation.",
		Tags:          []string{"QRIS Profile"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *QRISIDParam) (*StandardResponse, error) {
		pID, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("Invalid QRIS profile ID")
		}

		if err := svc.SetActiveProfile(ctx, pID); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "QRIS profile set as active"
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "public-get-active-qris",
		Method:        http.MethodGet,
		Path:          "/api/v1/qris",
		Summary:       "Get Active QRIS Profile",
		Description:   "Retrieves the currently active QRIS profile for payment displays.",
		Tags:          []string{"Public API"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*QRISResponse, error) {
		profile, err := svc.GetActiveProfile(ctx)
		if err != nil {
			return nil, huma.Error404NotFound("No active QRIS profile found")
		}

		resp := &QRISResponse{}
		resp.Body.Success = true
		resp.Body.Data = profile
		return resp, nil
	})
}
