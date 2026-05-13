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

type ShippingHandler struct {
	HandlerOption
}

func (h ShippingHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.ShippingFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	shipping, err := h.Services.Shipping.Find(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	shippingResp := []dto.ShippingResponse{}
	if len(shipping) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengiriman", shippingResp)
		return
	}

	for _, data := range shipping {

		shippingResp = append(shippingResp, dto.ShippingResponse{
			ID:          data.ID,
			Code:        data.Code,
			Name:        data.Name,
			Description: data.Description,
			Status:      data.IsActive,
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

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pengiriman", shippingResp)
	return
}

func (h ShippingHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.ShippingFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	shipping, err := h.Services.Shipping.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	shippingResp := []dto.ShippingResponse{}
	if len(shipping) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pengiriman", shippingResp)
		return
	}

	for _, data := range shipping {

		shippingResp = append(shippingResp, dto.ShippingResponse{
			ID:          data.ID,
			Code:        data.Code,
			Name:        data.Name,
			Description: data.Description,
			Status:      data.IsActive,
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

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pengiriman", shippingResp)
	return
}

func (h ShippingHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengiriman tidak valid"), nil)
		return
	}

	shipping, err := h.Services.Shipping.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	shippingResp := dto.ShippingResponse{
		ID:          shipping.ID,
		Code:        shipping.Code,
		Name:        shipping.Name,
		Description: shipping.Description,
		Status:      shipping.IsActive,
	}
	shippingResp.CreatedAt = shipping.CreatedAt.Format(constant.FeDatetimeFormat)
	shippingResp.CreatedBy = dto.UserAct{
		ID:       shipping.UserCreate.ID,
		FullName: shipping.UserCreate.FullName,
		Status:   shipping.UserCreate.Status,
	}
	shippingResp.UpdatedAt = shipping.UpdatedAt.Format(constant.FeDatetimeFormat)
	shippingResp.UpdatedBy = dto.UserAct{
		ID:       shipping.UserUpdate.ID,
		FullName: shipping.UserUpdate.FullName,
		Status:   shipping.UserUpdate.Status,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pengiriman", shippingResp)
	return
}

func (h ShippingHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateShippingRequest)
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

	err = h.Services.Shipping.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat pngiriman", nil)
	return
}

func (h ShippingHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateShippingRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengiriman tidak valid"), nil)
		return
	}

	err = h.Services.Shipping.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui pengiriman", nil)
	return
}

func (h ShippingHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pengiriman tidak valid"), nil)
		return
	}

	err = h.Services.Shipping.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus pengiriman", nil)
	return
}
