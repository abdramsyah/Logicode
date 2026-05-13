package handler

import (
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type SupplierHandler struct {
	HandlerOption
}

func (h SupplierHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.SupplierFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	suppliers, count, err := h.Services.Supplier.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	supplierResp := []dto.SupplierResponse{}
	res := commons.PaginateResponse{
		List:  supplierResp,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data suppliers", res)
		return
	}

	for _, data := range suppliers {
		supplierResp = append(supplierResp, dto.SupplierResponse{
			ID:           data.ID,
			Code:         data.Kode,
			Name:         data.Nama,
			Alamat:       data.Alamat,
			Alamat2:      data.SecondAddress,
			Kota:         data.Kota,
			Telp:         data.Telp,
			Fax:          data.Fax,
			Email:        data.Email,
			NoNPWP:       data.NoNPWP,
			SaldoDeposit: data.SaldoDeposit,

			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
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

	res.List = supplierResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan supplier", res)
	return
}

func (h SupplierHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.SupplierFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	suppliers, err := h.Services.Supplier.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	supplierResp := []dto.SupplierResponse{}
	if len(suppliers) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data suppliers", supplierResp)
		return
	}

	for _, data := range suppliers {
		supplierResp = append(supplierResp, dto.SupplierResponse{
			ID:           data.ID,
			Code:         data.Kode,
			Name:         data.Nama,
			Alamat:       data.Alamat,
			Alamat2:      data.SecondAddress,
			Kota:         data.Kota,
			Telp:         data.Telp,
			Fax:          data.Fax,
			Email:        data.Email,
			NoNPWP:       data.NoNPWP,
			SaldoDeposit: data.SaldoDeposit,

			CreatedAt: data.CreatedAt.Format(constant.FeDatetimeFormat),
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

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan supplier", supplierResp)
	return
}

func (h SupplierHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID supplier tidak valid"), nil)
		return
	}

	customer, err := h.Services.Supplier.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	supplierResp := dto.SupplierResponse{
		ID:           customer.ID,
		Code:         customer.Kode,
		Name:         customer.Nama,
		Alamat:       customer.Alamat,
		Alamat2:      customer.SecondAddress,
		Kota:         customer.Kota,
		Telp:         customer.Telp,
		Fax:          customer.Fax,
		Email:        customer.Email,
		NoNPWP:       customer.NoNPWP,
		SaldoDeposit: customer.SaldoDeposit,
		CreatedAt:    customer.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserAct{
			ID:       customer.UserCreate.ID,
			FullName: customer.UserCreate.FullName,
			Status:   customer.UserCreate.Status,
		},
		UpdatedAt: customer.UpdatedAt.Format(constant.FeDatetimeFormat),
		UpdatedBy: dto.UserAct{
			ID:       customer.UserUpdate.ID,
			FullName: customer.UserUpdate.FullName,
			Status:   customer.UserUpdate.Status,
		},
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan supplier", supplierResp)
	return
}

func (h SupplierHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateSupplierRequest)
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

	err = h.Services.Supplier.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat supplier", nil)
	return
}

func (h SupplierHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateSupplierRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID supplier tidak valid"), nil)
		return
	}

	err = h.Services.Supplier.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui supplier", nil)
	return
}

func (h SupplierHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID supplier tidak valid"), nil)
		return
	}

	err = h.Services.Supplier.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus supplier", nil)
	return
}

func (h SupplierHandler) FindForTransaction(c echo.Context) (resp dto.HttpResponse) {
	paymentMethods, err := h.Services.Supplier.FindForTransaction(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan supplier", paymentMethods)
	return
}
