package handler

import (
	"net/http"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type OTPHandler struct {
	HandlerOption
}

func (h OTPHandler) Request(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.OTPRequestRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request", zap.Error(err))
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	data, err := h.Services.OTP.Request(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "OTP requested successfully.", data)
	return
}

func (h OTPHandler) Validate(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.OTPValidateRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request", zap.Error(err))
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	data, err := h.Services.OTP.Validate(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "OTP validated successfully.", data)
	return
}
