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

type ProductHandler struct {
	HandlerOption
}

func (h ProductHandler) Upload(c echo.Context) (resp dto.HttpResponse) {
	err := h.Services.Product.Upload(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Upload produk berhasil", nil)
	return
}

func (h ProductHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateProductRequest)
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

	err = h.Services.Product.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan produk", nil)
	return
}

func (h ProductHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateProductRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk tidak valid"), nil)
		return
	}

	err = h.Services.Product.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil mengedit produk", nil)
	return
}

func (h ProductHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products, count, err := h.Services.Product.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.ProductJoinUserResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", res)
		return
	}

	for _, data := range products {
		// ✅ Perhitungan karton, pack, dan quantity yang benar
		totalCarton := data.Stock / (data.CartonToPack * data.PackToQuantity)
		remainderAfterCarton := data.Stock % (data.CartonToPack * data.PackToQuantity)
		totalPack := remainderAfterCarton / data.PackToQuantity
		totalQuantity := remainderAfterCarton % data.PackToQuantity

		product := dto.ProductJoinUserResponse{
			ID:                 data.ID,
			ItemCode:           data.ItemCode,
			ProductName:        data.ProductName,
			CategoryProduct:    data.CategoryProduct,
			SupplierCode:       data.Supplier.Kode,
			SupplierName:       data.Supplier.Nama,
			Stock:              data.Stock,
			PurchasePrice:      data.PurchasePrice.StringFixed(2),
			SellingPriceCarton: data.SellingPriceCarton.StringFixed(2),
			SellingPricePack:   data.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.SellingPricePcs.StringFixed(2),
			QuantityInCarton:   data.QuantityInCarton,
			QuantityInPack:     data.QuantityInPack,
			QuantityInPcs:      data.QuantityInPcs,
			Expired:            data.Expired.Format(constant.FeDatetimeFormat),
			CreatedAt:          data.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       data.UserCreate.ID,
				FullName: data.UserCreate.FullName,
			},
			UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
			UpdatedBy: dto.UserAct{
				ID:       data.UserUpdate.ID,
				FullName: data.UserUpdate.FullName,
			},
			CartonToPack:   data.CartonToPack,
			PackToQuantity: data.PackToQuantity,
			TotalCarton:    totalCarton,
			TotalPack:      totalPack,
			TotalQuantity:  totalQuantity,
		}

		respData = append(respData, product)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", res)
	return
}

func (h ProductHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products, err := h.Services.Product.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := dto.MobileProductResponse{}
	if len(products) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
		return
	}

	// promoProducts, err := h.Services.PromoProduct.FindAll(c, filter)
	// if err != nil {
	// 	resp = dto.FailedHttpResponse(err, nil)
	// 	return
	// }
	// promoProductResponse := []dto.PromoProductResponse{}
	// if len(promoProducts) > 0 {
	// 	for _, pp := range promoProducts {
	// 		promoProductResponse = append(promoProductResponse, dto.PromoProductResponse{
	// 			PromoID:            pp.ID,
	// 			ProductID:          pp.ProductID,
	// 			ItemCode:           pp.Product.ItemCode,
	// 			PurchasePrice:      pp.Product.PurchasePrice.StringFixed(2),
	// 			SellingPrice:       pp.Product.SellingPrice.StringFixed(2),
	// 			DiscountType:       pp.DiscountType,
	// 			DiscountPrice:      pp.DiscountPrice.StringFixed(2),
	// 			MinimumTransaction: pp.MinimumTransaction.StringFixed(2),
	// 		})
	// 	}
	// }

	productResponse := []dto.ProductResponse{}
	for _, data := range products {
		product := dto.ProductResponse{
			ID:          data.ID,
			ItemCode:    data.ItemCode,
			ProductName: data.ProductName,
			// SellingPrice: data.SellingPrice.StringFixed(2),
			SellingPriceCarton: data.SellingPriceCarton.StringFixed(2),
			SellingPricePack:   data.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.SellingPricePcs.StringFixed(2),
			Stock:              data.Stock,
		}
		productResponse = append(productResponse, product)
	}
	respData.Products = productResponse
	// respData.Promo = promoProductResponse
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
	return
}

func (h ProductHandler) FindAllPagination(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products, err := h.Services.Product.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := dto.MobileProductResponse{}
	if len(products) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
		return
	}

	promoProducts, err := h.Services.PromoProduct.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	promoProductResponse := []dto.PromoProductResponse{}
	if len(promoProducts) > 0 {
		for _, pp := range promoProducts {
			promoProductResponse = append(promoProductResponse, dto.PromoProductResponse{
				PromoID:            pp.ID,
				ProductID:          pp.ProductID,
				ItemCode:           pp.Product.ItemCode,
				PurchasePrice:      pp.Product.PurchasePrice.StringFixed(2),
				SellingPriceCarton: pp.Product.SellingPriceCarton.StringFixed(2),
				SellingPricePack:   pp.Product.SellingPricePack.StringFixed(2),
				SellingPricePcs:    pp.Product.SellingPricePcs.StringFixed(2),
				DiscountType:       pp.DiscountType,
				DiscountPrice:      pp.DiscountPrice.StringFixed(2),
				MinimumTransaction: pp.MinimumTransaction.StringFixed(2),
			})
		}
	}

	productResponse := []dto.ProductResponse{}
	for _, data := range products {
		product := dto.ProductResponse{
			ID:                 data.ID,
			ItemCode:           data.ItemCode,
			SellingPriceCarton: data.SellingPriceCarton.StringFixed(2),
			SellingPricePack:   data.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.SellingPricePcs.StringFixed(2),
			Stock:              data.Stock,
		}
		productResponse = append(productResponse, product)
	}
	respData.Products = productResponse
	respData.Promo = promoProductResponse
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
	return
}

func (h ProductHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk promo tidak valid"), nil)
		return
	}

	product, err := h.Services.Product.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	// respData := dto.ProductJoinUserResponse{}
	// ✅ Perhitungan karton, pack, dan quantity yang benar
	totalCarton := product.Stock / (product.CartonToPack * product.PackToQuantity)
	remainderAfterCarton := product.Stock % (product.CartonToPack * product.PackToQuantity)
	totalPack := remainderAfterCarton / product.PackToQuantity
	totalQuantity := remainderAfterCarton % product.PackToQuantity

	response := dto.ProductJoinUserResponse{
		ID:                 product.ID,
		ItemCode:           product.ItemCode,
		ProductName:        product.ProductName,
		CategoryProduct:    product.CategoryProduct,
		SupplierCode:       product.Supplier.Kode,
		SupplierName:       product.Supplier.Nama,
		Stock:              product.Stock,
		PurchasePrice:      product.PurchasePrice.StringFixed(2),
		SellingPriceCarton: product.SellingPriceCarton.StringFixed(2),
		SellingPricePack:   product.SellingPricePack.StringFixed(2),
		SellingPricePcs:    product.SellingPricePcs.StringFixed(2),
		Expired:            product.Expired.Format(constant.FeDateFormat),
		CreatedAt:          product.CreatedAt.Format(constant.FeDateFormat),
		CreatedBy: dto.UserAct{
			ID:       product.UserCreate.ID,
			FullName: product.UserCreate.FullName,
		},
		UpdatedAt: product.UpdatedAt.Format(constant.FeDateFormat),
		UpdatedBy: dto.UserAct{
			ID:       product.UserUpdate.ID,
			FullName: product.UserUpdate.FullName,
		},
		CartonToPack:   product.CartonToPack,
		PackToQuantity: product.PackToQuantity,
		TotalCarton:    totalCarton,
		TotalPack:      totalPack,
		TotalQuantity:  totalQuantity,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan Detail data produk", response)
	return
}
