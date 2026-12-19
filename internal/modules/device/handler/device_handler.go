package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"qris-automation-backend/internal/middleware"
	"qris-automation-backend/internal/modules/device/model"
	"qris-automation-backend/internal/modules/device/service"
)

type GenPairingCodeRequest struct {
	Body struct {
		DeviceName string `json:"device_name" example:"Samsung Galaxy A15 (Cashier)" doc:"Name of the listener device"`
	}
}

type PairingCodeResponse struct {
	Body struct {
		Success bool                     `json:"success"`
		Data    *model.DevicePairingCode `json:"data"`
	}
}

type PairDeviceRequest struct {
	Body struct {
		PairingCode string `json:"pairing_code" example:"829104" doc:"6-digit pairing code shown in dashboard"`
		Platform    string `json:"platform" example:"android" doc:"Device OS platform"`
		AppVersion  string `json:"app_version" example:"1.0.0" doc:"Mobile app version"`
	}
}

type PairDeviceResponse struct {
	Body struct {
		Success bool                `json:"success"`
		Data    *service.PairResult `json:"data"`
	}
}

type HeartbeatRequest struct {
	Body struct {
		AppVersion                string `json:"app_version" example:"1.0.0"`
		NotificationAccessEnabled bool   `json:"notification_access_enabled" example:"true"`
	}
}

type DeviceConfigResponse struct {
	Body struct {
		Success bool                  `json:"success"`
		Data    *service.DeviceConfig `json:"data"`
	}
}

type ListDevicesResponse struct {
	Body struct {
		Success bool                  `json:"success"`
		Data    []model.AndroidDevice `json:"data"`
	}
}

type DeviceIDParam struct {
	ID string `path:"id" doc:"Device UUID"`
}

type StandardResponse struct {
	Body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
}

func RegisterDeviceRoutes(api huma.API, svc service.DeviceService) {
	// Admin creates pairing code
	huma.Register(api, huma.Operation{
		OperationID:   "admin-generate-pairing-code",
		Method:        http.MethodPost,
		Path:          "/admin/devices/pairing-code",
		Summary:       "Generate Device Pairing Code",
		Description:   "Generates a short-lived 6-digit code to pair an Android Notification Listener app.",
		Tags:          []string{"Device Management"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *GenPairingCodeRequest) (*PairingCodeResponse, error) {
		pairing, err := svc.GeneratePairingCode(ctx, input.Body.DeviceName)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &PairingCodeResponse{}
		resp.Body.Success = true
		resp.Body.Data = pairing
		return resp, nil
	})

	// Android exchanges pairing code for device token
	huma.Register(api, huma.Operation{
		OperationID:   "device-pair",
		Method:        http.MethodPost,
		Path:          "/internal/devices/pair",
		Summary:       "Pair Android Device",
		Description:   "Exchanges pairing code for permanent device token.",
		Tags:          []string{"Internal Device API"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *PairDeviceRequest) (*PairDeviceResponse, error) {
		res, err := svc.PairDevice(ctx, input.Body.PairingCode, input.Body.Platform, input.Body.AppVersion)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		resp := &PairDeviceResponse{}
		resp.Body.Success = true
		resp.Body.Data = res
		return resp, nil
	})

	// Android heartbeat
	huma.Register(api, huma.Operation{
		OperationID:   "device-heartbeat",
		Method:        http.MethodPost,
		Path:          "/internal/devices/heartbeat",
		Summary:       "Device Heartbeat",
		Description:   "Periodic ping from Android device reporting status and notification permissions.",
		Tags:          []string{"Internal Device API"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *HeartbeatRequest) (*StandardResponse, error) {
		devIDVal := ctx.Value(middleware.CtxKeyDeviceID)
		if devIDVal == nil {
			return nil, huma.Error401Unauthorized("Device not authenticated")
		}
		deviceID := devIDVal.(uuid.UUID)

		if err := svc.Heartbeat(ctx, deviceID, input.Body.AppVersion, input.Body.NotificationAccessEnabled); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "Heartbeat recorded"
		return resp, nil
	})

	// Android gets listener configuration
	huma.Register(api, huma.Operation{
		OperationID:   "device-config",
		Method:        http.MethodGet,
		Path:          "/internal/devices/config",
		Summary:       "Get Device Config",
		Description:   "Returns bank package whitelist and heartbeat parameters for Android app.",
		Tags:          []string{"Internal Device API"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*DeviceConfigResponse, error) {
		cfg, err := svc.GetConfig(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &DeviceConfigResponse{}
		resp.Body.Success = true
		resp.Body.Data = cfg
		return resp, nil
	})

	// Admin lists devices
	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-devices",
		Method:        http.MethodGet,
		Path:          "/admin/devices",
		Summary:       "List Devices",
		Description:   "Lists all paired Android listener devices.",
		Tags:          []string{"Device Management"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*ListDevicesResponse, error) {
		list, err := svc.ListDevices(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListDevicesResponse{}
		resp.Body.Success = true
		resp.Body.Data = list
		return resp, nil
	})

	// Admin revokes device
	huma.Register(api, huma.Operation{
		OperationID:   "admin-revoke-device",
		Method:        http.MethodPost,
		Path:          "/admin/devices/{id}/revoke",
		Summary:       "Revoke Device",
		Description:   "Revokes a paired device permanently.",
		Tags:          []string{"Device Management"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *DeviceIDParam) (*StandardResponse, error) {
		devID, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("Invalid device ID")
		}

		if err := svc.RevokeDevice(ctx, devID); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "Device revoked successfully"
		return resp, nil
	})
}
