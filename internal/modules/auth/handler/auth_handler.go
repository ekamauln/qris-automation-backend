package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/auth/model"
	"qris-automation-backend/internal/modules/auth/service"
)

type LoginRequest struct {
	Body struct {
		Email    string `json:"email" example:"admin@anuku.local" doc:"Admin account email"`
		Password string `json:"password" example:"AdminSecret123!" doc:"Admin password"`
	}
}

type LoginResponse struct {
	Body struct {
		Success bool                `json:"success"`
		Data    service.LoginResult `json:"data"`
	}
}

type CreateAPIKeyRequest struct {
	Body struct {
		Name  string `json:"name" example:"Production Billing System" doc:"Friendly name of key"`
		Scope string `json:"scope" example:"all" doc:"API scope: all, invoices, read"`
	}
}

type CreateAPIKeyResponse struct {
	Body struct {
		Success bool                  `json:"success"`
		Data    service.CreatedAPIKey `json:"data"`
	}
}

type ListAPIKeysResponse struct {
	Body struct {
		Success bool           `json:"success"`
		Data    []model.APIKey `json:"data"`
	}
}

type RevokeAPIKeyRequest struct {
	ID string `path:"id" doc:"API Key UUID"`
}

type StandardResponse struct {
	Body struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
}

func RegisterAuthRoutes(api huma.API, svc service.AuthService) {
	huma.Register(api, huma.Operation{
		OperationID:   "auth-login",
		Method:        http.MethodPost,
		Path:          "/auth/login",
		Summary:       "Dashboard Login",
		Description:   "Authenticates admin user and returns a JWT bearer session token.",
		Tags:          []string{"Authentication"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *LoginRequest) (*LoginResponse, error) {
		res, err := svc.Login(ctx, input.Body.Email, input.Body.Password, "", "")
		if err != nil {
			return nil, huma.Error401Unauthorized("Invalid email or password")
		}

		resp := &LoginResponse{}
		resp.Body.Success = true
		resp.Body.Data = *res
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-create-api-key",
		Method:        http.MethodPost,
		Path:          "/admin/api-keys",
		Summary:       "Create API Key",
		Description:   "Generates a new API Key for external client integration.",
		Tags:          []string{"API Keys"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *CreateAPIKeyRequest) (*CreateAPIKeyResponse, error) {
		res, err := svc.CreateAPIKey(ctx, input.Body.Name, input.Body.Scope)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &CreateAPIKeyResponse{}
		resp.Body.Success = true
		resp.Body.Data = *res
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-list-api-keys",
		Method:        http.MethodGet,
		Path:          "/admin/api-keys",
		Summary:       "List API Keys",
		Description:   "Returns all generated API keys without raw secrets.",
		Tags:          []string{"API Keys"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*ListAPIKeysResponse, error) {
		keys, err := svc.ListAPIKeys(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &ListAPIKeysResponse{}
		resp.Body.Success = true
		resp.Body.Data = keys
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-revoke-api-key",
		Method:        http.MethodDelete,
		Path:          "/admin/api-keys/{id}",
		Summary:       "Revoke API Key",
		Description:   "Revokes an API key so it cannot be used anymore.",
		Tags:          []string{"API Keys"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *RevokeAPIKeyRequest) (*StandardResponse, error) {
		keyID, err := uuid.Parse(input.ID)
		if err != nil {
			return nil, huma.Error400BadRequest("Invalid key id")
		}

		if err := svc.RevokeAPIKey(ctx, keyID); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &StandardResponse{}
		resp.Body.Success = true
		resp.Body.Message = "API key revoked successfully"
		return resp, nil
	})
}
