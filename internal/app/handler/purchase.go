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

type PurchaseHandler struct {
	HandlerOption
}

func (h PurchaseHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.PurchaseFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	purchase, count, err := h.Services.Purchase.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	purchaseResp := []dto.PurchaseResponse{}
	res := commons.PaginateResponse{
		List:  purchaseResp,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pembelian", res)
		return
	}

	for _, data := range purchase {
		purchaseResp = append(purchaseResp, dto.PurchaseResponse{
			ID:   data.ID,
			Code: data.Code,
			Supplier: dto.SupplierResponse{
				ID:   data.Supplier.ID,
				Code: data.Supplier.Kode,
				Name: data.Supplier.Nama,
			},
			KodeKas: data.ProviderMerchants.Code,
			ProviderMerchant: dto.ProviderMerchantEmbed{
				ID:   data.ProviderMerchants.ID,
				Name: data.ProviderMerchants.Name,
				Code: data.ProviderMerchants.Code,
			},
			Keterangan: data.Keterangan,
			Diskon:     data.Diskon,
			Tax:        data.Tax,
			Quantity:   data.Quantity,
			Lunas:      data.Lunas,
			Hutang:     data.Hutang,
			Po:         data.Po,
			JasaKirim:  data.Shipping.Name,
			Shipping: dto.ShippingEmbed{
				ID:   data.Shipping.ID,
				Name: data.Shipping.Name,
				Code: data.Shipping.Code,
			},
			BiayaKirim:           data.BiayaKirim,
			GrandTotal:           data.GrandTotal,
			KekuranganDeposit:    data.KekuranganDeposit,
			PenggunaanDeposit:    data.PenggunaanDeposit,
			KekuranganSdhDibayar: data.KekuranganSudahBayar,
			CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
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
	res.List = purchaseResp
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pembelian", res)
	return
}

func (h PurchaseHandler) FindAll(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.PurchaseFilter)
	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	purchase, err := h.Services.Purchase.FindAll(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	purchaseResp := []dto.PurchaseResponse{}
	if len(purchase) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan semua pembelian", purchaseResp)
		return
	}

	for _, data := range purchase {
		purchaseResp = append(purchaseResp, dto.PurchaseResponse{
			ID:   data.ID,
			Code: data.Code,
			Supplier: dto.SupplierResponse{
				ID:   data.Supplier.ID,
				Code: data.Supplier.Kode,
				Name: data.Supplier.Nama,
			},
			KodeKas: data.ProviderMerchants.Code,
			ProviderMerchant: dto.ProviderMerchantEmbed{
				ID:   data.ProviderMerchants.ID,
				Name: data.ProviderMerchants.Name,
				Code: data.ProviderMerchants.Code,
			},
			Keterangan: data.Keterangan,
			Diskon:     data.Diskon,
			Tax:        data.Tax,
			Quantity:   data.Quantity,
			Lunas:      data.Lunas,
			Hutang:     data.Hutang,
			Po:         data.Po,
			JasaKirim:  data.Shipping.Name,
			Shipping: dto.ShippingEmbed{
				ID:   data.Shipping.ID,
				Name: data.Shipping.Name,
				Code: data.Shipping.Code,
			},
			BiayaKirim: data.BiayaKirim,
			// LokasiStok:           data.LokasiStok,
			KekuranganDeposit:    data.KekuranganDeposit,
			PenggunaanDeposit:    data.PenggunaanDeposit,
			KekuranganSdhDibayar: data.KekuranganSudahBayar,
			CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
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

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan all pembelian", purchaseResp)
	return
}

func (h PurchaseHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pembelian tidak valid"), nil)
		return
	}

	data, err := h.Services.Purchase.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	purchaseResp := dto.PurchaseResponse{
		ID:   data.ID,
		Code: data.Code,
		Supplier: dto.SupplierResponse{
			ID:           data.Supplier.ID,
			Code:         data.Supplier.Kode,
			Name:         data.Supplier.Nama,
			SaldoDeposit: data.Supplier.SaldoDeposit,
		},
		KodeKas: data.ProviderMerchants.Code,
		ProviderMerchant: dto.ProviderMerchantEmbed{
			ID:   data.ProviderMerchants.ID,
			Name: data.ProviderMerchants.Name,
			Code: data.ProviderMerchants.Code,
		},
		Keterangan: data.Keterangan,
		Diskon:     data.Diskon,
		Tax:        data.Tax,
		Quantity:   data.Quantity,
		Lunas:      data.Lunas,
		Hutang:     data.Hutang,
		Po:         data.Po,
		JasaKirim:  data.Shipping.Name,
		Shipping: dto.ShippingEmbed{
			ID:   data.Shipping.ID,
			Name: data.Shipping.Name,
			Code: data.Shipping.Code,
		},
		BiayaKirim: data.BiayaKirim,
		// LokasiStok:           data.LokasiStok,
		KekuranganDeposit:    data.KekuranganDeposit,
		PenggunaanDeposit:    data.PenggunaanDeposit,
		KekuranganSdhDibayar: data.KekuranganSudahBayar,
		GrandTotal:           data.GrandTotal,
		CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserAct{
			ID:       data.UserCreate.ID,
			FullName: data.UserCreate.FullName,
			Status:   data.UserCreate.Status,
		},
		UpdatedAt: data.UpdatedAt.Format(constant.FeDatetimeFormat),
		Products:  []dto.ProductPurchaseResponse{},
	}

	for _, product := range data.ProductPurchase {
		purchaseResp.Products = append(purchaseResp.Products, dto.ProductPurchaseResponse{
			ID:                 product.ID,
			ItemCode:           product.ItemCode,
			ProductName:        product.Product.ProductName,
			CategoryProduct:    product.Product.CategoryProduct,
			SellingPriceCarton: product.Product.SellingPriceCarton,
			SellingPricePack:   product.Product.SellingPricePack,
			SellingPricePcs:    product.Product.SellingPricePcs,
			Expired:            product.Product.Expired.Format(constant.FeDatetimeFormat),
			// StockInCarton:      product.Product.StockInCarton,
			// StockInPack:        product.Product.StockInPack,
			// StockInQuantity:    product.Product.StockInQuantity,
			Price:            product.PurchasePrice,
			QuantityInCarton: product.QuantityInCarton,
			QuantityInPack:   product.QuantityInPack,
			QuantityInPcs:    product.QuantityInPcs,
			UpdatedAt:        product.UpdatedAt.Format(constant.FeDatetimeFormat),
		})
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pembelian", purchaseResp)
	return
}

func (h PurchaseHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdatePurchaseRequest)
	if err = c.Bind(req); err != nil {
		h.HandlerOption.Options.Logger.Error("Error bind request",
			zap.Error(err),
		)
		resp = dto.FailedHttpResponse(util.ErrBindRequest(), nil)
		return
	}

	err = h.Services.Purchase.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil membuat pembelian", nil)
	return
}

func (h PurchaseHandler) Update(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.CreateUpdatePurchaseRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pembelian tidak valid"), nil)
		return
	}

	err = h.Services.Purchase.Update(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui pembelian", nil)
	return
}

func (h PurchaseHandler) Delete(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pembelian tidak valid"), nil)
		return
	}

	err = h.Services.Purchase.Delete(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus pembelian", nil)
	return
}
