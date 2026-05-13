package handler

import (
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"

	"github.com/labstack/echo/v4"
)

type ProductHistoryHandler struct {
	HandlerOption
}

func (h ProductHistoryHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products, count, err := h.Services.ProductHistory.Find(c, pConfig, filter)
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

		product := dto.ProductJoinUserResponse{
			ID:                 data.ID,
			ItemCode:           data.ItemCode,
			ProductName:        data.ProductName,
			CategoryProduct:    data.CategoryProduct, // Asumsi ada field ini di data
			SupplierCode:       data.Supplier.Kode,   // Asumsi ada field ini di data
			SupplierName:       data.Supplier.Nama,   // Asumsi ada field ini di data
			Stock:              data.Stock,
			PurchasePrice:      data.PurchasePrice.StringFixed(2),      // Format string dengan dua angka desimal
			SellingPriceCarton: data.SellingPriceCarton.StringFixed(2), // Format string dengan dua angka desimal
			SellingPricePack:   data.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.SellingPricePcs.StringFixed(2),
			Expired:            data.Expired.Format(constant.FeDatetimeFormat), // Format tanggal sesuai kebutuhan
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
			// TotalCarton:    totalCarton,   // Pastikan Anda menghitung ini di code sebelumnya
			// TotalPack:      totalPack,     // Pastikan Anda menghitung ini di code sebelumnya
			// TotalQuantity:  totalQuantity, // Pastikan Anda menghitung ini di code sebelumnya
		}

		// discountDays := map[string]int{}
		// discountDays["senin"] = data.DiscountInMonday
		// discountDays["selasa"] = data.DiscountInTuesday
		// discountDays["rabu"] = data.DiscountInWednesday
		// discountDays["kamis"] = data.DiscountInThursday
		// discountDays["jumat"] = data.DiscountInFriday
		// discountDays["sabtu"] = data.DiscountInSaturday
		// discountDays["minggu"] = data.DiscountInSunday
		// product.DiscountDays = discountDays
		respData = append(respData, product)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", res)
	return
}

func (h ProductHistoryHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.ProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products, err := h.Services.ProductHistory.FindAll(c, filter)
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
				SellingPriceCarton: pp.Product.SellingPriceCarton.StringFixed(2), // Format string dengan dua angka desimal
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
			ProductName:        data.ProductName,
			CategoryProduct:    data.CategoryProduct, // Asumsi ada field ini di data
			SupplierCode:       data.Supplier.Kode,   // Asumsi ada field ini di data
			SupplierName:       data.Supplier.Nama,   // Asumsi ada field ini di data
			Stock:              data.Stock,
			PurchasePrice:      data.PurchasePrice.StringFixed(2),      // Format string dengan dua angka desimal
			SellingPriceCarton: data.SellingPriceCarton.StringFixed(2), // Format string dengan dua angka desimal
			SellingPricePack:   data.SellingPricePack.StringFixed(2),
			SellingPricePcs:    data.SellingPricePcs.StringFixed(2),
			Expired:            data.Expired.Format(constant.FeDatetimeFormat), // Format tanggal sesuai kebutuhan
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
			// TotalCarton:    totalCarton,   // Pastikan Anda menghitung ini di code sebelumnya
			// TotalPack:      totalPack,     // Pastikan Anda menghitung ini di code sebelumnya
			// TotalQuantity:  totalQuantity, // Pastikan Anda menghitung ini di code sebelumnya
		}

		productResponse = append(productResponse, product)
	}
	respData.Products = productResponse
	respData.Promo = promoProductResponse
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
	return
}
