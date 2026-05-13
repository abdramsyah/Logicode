package handler

import (
	"net/http"
	"strconv"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type StoreHandler struct {
	HandlerOption
}

func (h StoreHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.StoreFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stores, count, err := h.Services.Store.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	storeResp := []dto.StoreResponse{}
	res := commons.PaginateResponse{
		List:  storeResp,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua toko", res)
		return
	}

	for _, data := range stores {
		store := dto.StoreResponse{
			ID:          data.ID,
			Name:        data.Name,
			StoreCode:   data.StoreCode,
			Address:     data.Address,
			Province:    data.Province,
			City:        data.City,
			ZipCode:     data.ZipCode.String,
			PhoneNumber: data.PhoneNumber,
			WaNumber:    data.WaNumber,
			Status:      data.Status,
			CreatedAt:   data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
			},
		}
		storeResp = append(storeResp, store)
	}

	res.List = storeResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua toko", res)
	return
}

func (h StoreHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID toko tidak valid"), nil)
		return
	}

	store, err := h.Services.Store.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	storeResp := dto.StoreResponse{}

	storeResp.ID = store.ID
	storeResp.Address = store.Address
	storeResp.Name = store.Name
	storeResp.StoreCode = store.StoreCode
	storeResp.CreatedAt = store.CreatedAt.Format(constant.FeDatetimeFormat)
	storeResp.CreatedBy = dto.UserAct{
		ID:       store.UserCreate.ID,
		FullName: store.UserCreate.FullName,
	}
	storeResp.UpdatedAt = store.UpdatedAt.Format(constant.FeDatetimeFormat)
	storeResp.UpdatedBy = dto.UserAct{
		ID:       store.UserUpdate.ID,
		FullName: store.UserUpdate.FullName,
	}
	storeResp.City = store.City
	storeResp.Province = store.Province
	storeResp.ZipCode = store.ZipCode.String
	storeResp.PhoneNumber = store.PhoneNumber
	storeResp.WaNumber = store.WaNumber
	storeResp.Status = store.Status

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan toko", storeResp)
	return
}

func (h StoreHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateStoreRequest)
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

	err = h.Services.Store.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan toko", nil)
	return
}

func (h StoreHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateStoreRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID toko tidak valid"), nil)
		return
	}

	err = h.Services.Store.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui toko", nil)
	return
}

func (h StoreHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID toko tidak valid"), nil)
		return
	}

	err = h.Services.Store.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus toko ", nil)
	return
}

func (h StoreHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.StoreFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stores, err := h.Services.Store.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	storeResp := []dto.StoreResponse{}
	if len(stores) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua toko", storeResp)
		return
	}

	for _, data := range stores {
		store := dto.StoreResponse{
			ID:          data.ID,
			Name:        data.Name,
			StoreCode:   data.StoreCode,
			Address:     data.Address,
			Province:    data.Province,
			City:        data.City,
			ZipCode:     data.ZipCode.String,
			PhoneNumber: data.PhoneNumber,
			WaNumber:    data.WaNumber,
			Status:      data.Status,
			CreatedAt:   data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
			},
		}
		storeResp = append(storeResp, store)
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua toko", storeResp)
	return
}
