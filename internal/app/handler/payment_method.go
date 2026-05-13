package handler

import (
	"net/http"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type PaymentMethodHandler struct {
	HandlerOption
}

func (h PaymentMethodHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.PaymentMethodFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	paymentMethods, err := h.Services.PaymentMethod.Find(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	paymentMethodResp := []dto.PaymentMethodResponse{}
	if len(paymentMethods) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua metode pembayaran", paymentMethodResp)
		return
	}

	description := ""
	for _, data := range paymentMethods {
		// if data.Description.Valid {
		// 	description = data.Description.String
		// }
		paymentMethodResp = append(paymentMethodResp, dto.PaymentMethodResponse{
			ID:          data.ID,
			Code:        data.Code,
			Name:        data.Name,
			Description: description,
			Status:      data.Status,
			CreatedAt:   data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
				Status:   data.UserCreate.Status,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
				Status:   data.UserUpdate.Status,
			},
		})
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan metode pembayaran", paymentMethodResp)
	return
}

func (h PaymentMethodHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID metode pembayaran tidak valid"), nil)
		return
	}

	paymentMethod, err := h.Services.PaymentMethod.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	paymentMethodResp := dto.PaymentMethodResponse{
		// ID:   paymentMethod.ID,
		// Code: paymentMethod.Code,
		// Name: paymentMethod.Name,
		// // Description: paymentMethod.Description,
		// Status: paymentMethod.Status
	}
	description := ""
	if paymentMethod.Description.Valid {
		description = paymentMethod.Description.String
	}
	paymentMethodResp.ID = paymentMethod.ID
	paymentMethodResp.Code = paymentMethod.Code
	paymentMethodResp.Name = paymentMethod.Name
	paymentMethodResp.Description = description
	paymentMethodResp.Status = paymentMethod.Status
	paymentMethodResp.CreatedAt = paymentMethod.CreatedAt.Format(constant.FeDatetimeFormat)
	paymentMethodResp.CreatedBy = dto.UserAct{
		ID:       paymentMethod.UserCreate.ID,
		FullName: paymentMethod.UserCreate.FullName,
		Status:   paymentMethod.UserCreate.Status,
	}
	paymentMethodResp.UpdatedAt = paymentMethod.UpdatedAt.Format(constant.FeDatetimeFormat)
	paymentMethodResp.UpdatedBy = dto.UserAct{
		ID:       paymentMethod.UserUpdate.ID,
		FullName: paymentMethod.UserUpdate.FullName,
		Status:   paymentMethod.UserUpdate.Status,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan metode pembayaran", paymentMethodResp)
	return
}

func (h PaymentMethodHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdatePaymentMethodRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}
	req.Status = constant.PaymentMethodStatusActive
	err = req.Validate()
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation(err.Error()), nil)
		return
	}

	err = h.Services.PaymentMethod.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat metode pembayaran", nil)
	return
}

func (h PaymentMethodHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdatePaymentMethodRequest)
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

	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID metode pembayaran tidak valid"), nil)
		return
	}

	err = h.Services.PaymentMethod.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui metode pembayaran", nil)
	return
}

func (h PaymentMethodHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID metode pembayaran tidak valid"), nil)
		return
	}

	err = h.Services.PaymentMethod.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus metode pembayaran", nil)
	return
}

func (h PaymentMethodHandler) FindForTransaction(c echo.Context) (resp dto.HttpResponse) {
	paymentMethods, err := h.Services.PaymentMethod.FindForTransaction(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan metode pembayaran", paymentMethods)
	return
}
