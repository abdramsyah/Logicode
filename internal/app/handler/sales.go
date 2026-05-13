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

type SalesHandler struct {
	HandlerOption
}

func (h SalesHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.SalesFilter)
	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	sales, count, err := h.Services.Sales.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	salesResp := []dto.SalesResponse{}
	res := commons.PaginateResponse{
		List:  salesResp,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua sales", res)
		return
	}

	for _, data := range sales {
		salesResp = append(salesResp, dto.SalesResponse{
			ID:           data.ID,
			Code:         data.Code,
			Name:         data.Name,
			Nik:          data.Nik,
			NPWP:         data.NPWP,
			Alamat:       data.Alamat,
			Telp:         data.Telp,
			Divisi:       data.Divisi,
			NoRekening:   data.NoRekening,
			BankName:     data.BankName,
			StartWorking: data.StartWorking.Format(constant.FeDateFormat),
			CreatedAt:    data.CreatedAt.Format(constant.FeDatetimeFormat),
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
	res.List = salesResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan sales", res)
	return
}

func (h SalesHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.SalesFilter)
	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	sales, count, err := h.Services.Sales.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	salesResp := []dto.SalesResponse{}
	res := commons.PaginateResponse{
		List:  salesResp,
		Count: count,
	}
	if len(salesResp) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua sales", res)
		return
	}

	for _, data := range sales {
		salesResp = append(salesResp, dto.SalesResponse{
			ID:           data.ID,
			Code:         data.Code,
			Name:         data.Name,
			Nik:          data.Nik,
			NPWP:         data.NPWP,
			Alamat:       data.Alamat,
			Telp:         data.Telp,
			Divisi:       data.Divisi,
			NoRekening:   data.NoRekening,
			BankName:     data.BankName,
			StartWorking: data.StartWorking.Format(constant.FeDateFormat),
			CreatedAt:    data.CreatedAt.Format(constant.FeDatetimeFormat),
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
	// res.List = salesResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan sales", salesResp)
	return
}

func (h SalesHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID sales tidak valid"), nil)
		return
	}

	data, err := h.Services.Sales.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	paymentMethodResp := dto.SalesResponse{ID: data.ID,
		Code:         data.Code,
		Name:         data.Name,
		Nik:          data.Nik,
		NPWP:         data.NPWP,
		Alamat:       data.Alamat,
		Telp:         data.Telp,
		Divisi:       data.Divisi,
		NoRekening:   data.NoRekening,
		BankName:     data.BankName,
		StartWorking: data.StartWorking.Format(constant.FeDateFormat),
		CreatedAt:    data.CreatedAt.Format(constant.FeDatetimeFormat),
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
		}}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan sales", paymentMethodResp)
	return
}

func (h SalesHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateSalesRequest)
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

	err = h.Services.Sales.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat sales", nil)
	return
}

func (h SalesHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateSalesRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID sales tidak valid"), nil)
		return
	}

	err = h.Services.Sales.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui sales", nil)
	return
}

func (h SalesHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID sales tidak valid"), nil)
		return
	}

	err = h.Services.Sales.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus sales", nil)
	return
}

func (h SalesHandler) FindForTransaction(c echo.Context) (resp dto.HttpResponse) {
	paymentMethods, err := h.Services.Sales.FindForTransaction(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan sales", paymentMethods)
	return
}
