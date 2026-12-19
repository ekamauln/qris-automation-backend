package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"qris-automation-backend/internal/modules/dashboard/service"
)

type SummaryResponse struct {
	Body struct {
		Success bool                      `json:"success"`
		Data    *service.DashboardSummary `json:"data"`
	}
}

func RegisterDashboardRoutes(api huma.API, svc service.DashboardService) {
	huma.Register(api, huma.Operation{
		OperationID:   "dashboard-summary",
		Method:        http.MethodGet,
		Path:          "/dashboard/summary",
		Summary:       "Dashboard Summary",
		Description:   "Provides real-time metrics and summary data for the SvelteKit dashboard.",
		Tags:          []string{"Dashboard"},
		DefaultStatus: http.StatusOK,
	}, func(ctx context.Context, input *struct{}) (*SummaryResponse, error) {
		summary, err := svc.GetSummary(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		resp := &SummaryResponse{}
		resp.Body.Success = true
		resp.Body.Data = summary
		return resp, nil
	})
}
