package handler

import (
	"github.com/labstack/echo/v4"
	"net/http"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
)

type HealthHandler struct {
	HandlerOption
}

func (h HealthHandler) Check(ctx echo.Context) (resp dto.HttpResponse) {
	healthResp := h.Services.Health.CheckHealth(ctx)
	resp = dto.HttpResponse{
		Status:     constant.RespSuccessStatus,
		Code:       "-",
		Message:    healthResp.Message,
		HttpStatus: http.StatusOK,
	}
	return
}
