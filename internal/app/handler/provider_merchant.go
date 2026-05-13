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

type ProviderMerchantHandler struct {
	HandlerOption
}

func (h ProviderMerchantHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.ProviderMerchantFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	providerMerchants, count, err := h.Services.ProviderMerchant.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.ProviderMerchantResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua provider merchants", res)
		return
	}

	for _, data := range providerMerchants {
		providerMerchant := dto.ProviderMerchantResponse{
			ID:        data.ID,
			Name:      data.Name,
			Code:      data.Code,
			IsDefault: data.IsDefault,
			Saldo:     data.Saldo,
			Status:    data.Status,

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
			// PaymentMethod: dto.PaymentMethodEmbed{
			// 	// ID:   data.PaymentMethod.ID,
			// 	// Code: data.PaymentMethod.Code,
			// 	// Name: data.PaymentMethod.Name,
			// },
			// AdditionalData: data.AdditionalData,
		}
		respData = append(respData, providerMerchant)
	}
	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua provider merchants", res)
	return
}

func (h ProviderMerchantHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.ProviderMerchantFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	providerMerchants, _, err := h.Services.ProviderMerchant.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.ProviderMerchantResponse{}
	if len(providerMerchants) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua provider merchants", respData)
		return
	}

	for _, data := range providerMerchants {
		providerMerchant := dto.ProviderMerchantResponse{
			ID:        data.ID,
			Name:      data.Name,
			Code:      data.Code,
			IsDefault: data.IsDefault,
			Status:    data.Status,
			Saldo:     data.Saldo,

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
		}
		respData = append(respData, providerMerchant)
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua provider merchants", respData)
	return
}

func (h ProviderMerchantHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID provider merchant tidak valid"), nil)
		return
	}

	providerMerchant, err := h.Services.ProviderMerchant.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	providerMerchantResp := dto.ProviderMerchantResponse{}

	providerMerchantResp.ID = providerMerchant.ID
	providerMerchantResp.Name = providerMerchant.Name
	providerMerchantResp.Code = providerMerchant.Code
	// providerMerchantResp.Nns = providerMerchant.Nns
	// providerMerchantResp.GloballyUniqueIdentifier = providerMerchant.GloballyUniqueIdentifier
	// providerMerchantResp.MerchantCriteria = providerMerchant.MerchantCriteria
	// providerMerchantResp.Mid = providerMerchant.Mid
	// providerMerchantResp.GloballyUniqueIdentifierGpn = providerMerchant.GloballyUniqueIdentifierGpn
	// providerMerchantResp.NmidGpn = providerMerchant.NmidGpn
	// providerMerchantResp.MerchantCriteriaGpn = providerMerchant.MerchantCriteriaGpn
	// providerMerchantResp.MerchantCategoryCode = providerMerchant.MerchantCategoryCode
	// providerMerchantResp.MerchantName = providerMerchant.MerchantName
	// providerMerchantResp.MerchantCity = providerMerchant.MerchantCity
	// providerMerchantResp.PostalCode = providerMerchant.PostalCode
	providerMerchantResp.IsDefault = providerMerchant.IsDefault
	providerMerchantResp.Status = providerMerchant.Status
	providerMerchantResp.Saldo = providerMerchant.Saldo
	// providerMerchantResp.QRISSupport = providerMerchant.QRISSupport
	// if providerMerchant.QRISType != nil {
	// 	providerMerchantResp.QRISType = providerMerchant.QRISType.String
	// }
	providerMerchantResp.CreatedAt = providerMerchant.CreatedAt.Format(constant.FeDatetimeFormat)
	providerMerchantResp.CreatedBy = dto.UserAct{
		ID:       providerMerchant.UserCreate.ID,
		FullName: providerMerchant.UserCreate.FullName,
		Status:   providerMerchant.UserCreate.Status,
	}
	providerMerchantResp.UpdatedAt = providerMerchant.UpdatedAt.Format(constant.FeDatetimeFormat)
	providerMerchantResp.UpdatedBy = dto.UserAct{
		ID:       providerMerchant.UserUpdate.ID,
		FullName: providerMerchant.UserUpdate.FullName,
		Status:   providerMerchant.UserUpdate.Status,
	}
	// providerMerchantResp.PaymentMethod = dto.PaymentMethodEmbed{
	// ID:   providerMerchant.PaymentMethod.ID,
	// Code: providerMerchant.PaymentMethod.Code,
	// Name: providerMerchant.PaymentMethod.Name,
	// }
	// providerMerchantResp.AdditionalData = providerMerchant.AdditionalData

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan provider merchant", providerMerchantResp)
	return
}

func (h ProviderMerchantHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateProviderMerchantRequest)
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

	err = h.Services.ProviderMerchant.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan provider merchant", nil)
	return
}

func (h ProviderMerchantHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdateProviderMerchantRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID provider merchant tidak valid"), nil)
		return
	}

	err = h.Services.ProviderMerchant.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui provider merchant", nil)
	return
}

func (h ProviderMerchantHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID provider merchant tidak valid"), nil)
		return
	}

	err = h.Services.ProviderMerchant.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus provider merchant ", nil)
	return
}
