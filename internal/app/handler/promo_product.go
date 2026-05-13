package handler

import (
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type PromoProductHandler struct {
	HandlerOption
}

func (h PromoProductHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	promoProducts, count, err := h.Services.PromoProduct.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.PromoProductJoinUserResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", res)
		return
	}

	for _, data := range promoProducts {
		taxAmount := decimal.Zero
		// if data.Product.TaxValue != 0 {
		// 	if data.DiscountPrice.GreaterThan(decimal.Zero) {
		// 		taxAmount = util.PPN11Calculation(data.DiscountPrice)
		// 	} else {
		// 		taxAmount = util.PPN11Calculation(data.Product.SellingPrice)
		// 	}
		// }
		promo := dto.PromoProductResponse{
			PromoID:   data.ID,
			ProductID: data.ProductID,
			ItemCode:  data.Product.ItemCode,
			// Barcode:            data.Product.Barcode,
			// ItemShortName:      data.Product.ItemShortName,
			// ItemLongName:       data.Product.ItemLongName,
			// SalesUnit:          data.Product.SalesUnit,
			// TaxCategory:        data.Product.TaxCategory,
			// TaxValue:           data.Product.TaxValue,
			TaxAmount:          taxAmount.StringFixed(2),
			SellingPriceCarton: data.Product.SellingPriceCarton.StringFixed(2),
			SellingPricePack:   data.Product.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.Product.SellingPricePcs.StringFixed(2),
			DiscountType:       data.DiscountType,
			DiscountPrice:      data.DiscountPrice.StringFixed(2),
			MinimumTransaction: data.MinimumTransaction.StringFixed(2),
		}
		product := dto.PromoProductJoinUserResponse{
			PromoProductResponse: promo,
			CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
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
		respData = append(respData, product)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk promo", res)
	return
}

func (h PromoProductHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreatePromoProductRequest)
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

	err = h.Services.PromoProduct.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan produk promo", nil)
	return
}

func (h PromoProductHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.UpdatePromoProductRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk promo tidak valid"), nil)
		return
	}

	err = h.Services.PromoProduct.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui produk promo", nil)
	return
}

func (h PromoProductHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk promo tidak valid"), nil)
		return
	}

	err = h.Services.PromoProduct.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus produk promo ", nil)
	return
}

func (h PromoProductHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk promo tidak valid"), nil)
		return
	}

	data, err := h.Services.PromoProduct.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	taxAmount := decimal.Zero
	// if data.Product.TaxValue != 0 {
	// 	if data.DiscountPrice.GreaterThan(decimal.Zero) {
	// 		taxAmount = util.PPN11Calculation(data.DiscountPrice)
	// 	} else {
	// 		taxAmount = util.PPN11Calculation(data.Product.SellingPrice)
	// 	}
	// }
	promo := dto.PromoProductResponse{
		PromoID:   data.ID,
		ProductID: data.ProductID,
		ItemCode:  data.Product.ItemCode,
		// Barcode:            data.Product.Barcode,
		// ItemShortName:      data.Product.ItemShortName,
		// ItemLongName:       data.Product.ItemLongName,
		// SalesUnit:          data.Product.SalesUnit,
		// TaxCategory:        data.Product.TaxCategory,
		// TaxValue:           data.Product.TaxValue,
		TaxAmount:          taxAmount.StringFixed(2),
		SellingPriceCarton: data.Product.SellingPriceCarton.StringFixed(2),
		SellingPricePack:   data.Product.SellingPricePack.StringFixed(2),
		SellingPricePcs:    data.Product.SellingPricePcs.StringFixed(2),
		DiscountType:       data.DiscountType,
		DiscountPrice:      data.DiscountPrice.StringFixed(2),
		MinimumTransaction: data.MinimumTransaction.StringFixed(2),
	}
	promoResp := dto.PromoProductJoinUserResponse{
		PromoProductResponse: promo,
		CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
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

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan produk promo", promoResp)
	return
}
