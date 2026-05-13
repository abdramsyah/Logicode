package handler

import (
	"errors"
	"net/http"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type AuthHandler struct {
	HandlerOption
}

func (h AuthHandler) Login(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.LoginRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	token, err := h.Services.Auth.Login(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Login success", token)
	return
}

func (h AuthHandler) Logout(c echo.Context) (resp dto.HttpResponse) {
	var err error
	actx, err := util.NewAppContext(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	userID := actx.GetUserID()
	accessUUID := actx.GetAccessUUID()
	err = h.Services.Auth.Logout(c, userID, accessUUID)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Logout success", nil)
	return
}

func (h AuthHandler) RefreshToken(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.RefreshTokenRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	token, err := h.Services.Auth.RefreshToken(c, req.RefreshToken)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Refresh token success", token)
	return
}

func (h AuthHandler) ForgotPassword(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.PasswordResetRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind PasswordReset request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	err = h.Services.Auth.SendForgotPasswordLink(c, req.Email)
	if err != nil && !errors.Is(err, util.ErrDataNotFound()) {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Tautan lupa kata sandi berhasil dikirim, silahkan periksa email anda", nil)
	return
}

func (h AuthHandler) ForgotPasswordCheckToken(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.ForgotPasswordCheckTokenRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind ForgotPasswordCheckTokenRequest request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	err = h.Services.Auth.ForgotPasswordCheckToken(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Token lupa kata sandi valid", nil)
	return
}

func (h AuthHandler) ForgotPasswordProcess(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.ForgotPasswordProcessRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind ForgotPasswordProcessRequest request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	err = h.Services.Auth.ForgotPasswordProcess(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui kata sandi", nil)
	return
}
