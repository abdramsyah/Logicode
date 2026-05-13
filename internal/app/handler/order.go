package handler

import (
	"fmt"
	"net/http"
	"os"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"sort"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type OrderHandler struct {
	HandlerOption
}

func (h OrderHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.OrderRequest)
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

	order, err := h.Services.Order.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	dataResp := dto.CreateOrderResponse{
		ID: order.ID,
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan pesanan", dataResp)
	return
}

func (h OrderHandler) FindOrderHistories(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.OrderHistoryFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	orders, count, err := h.Services.Order.FindOrderHistories(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.OrderHistoriesResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data pesanan", res)
		return
	}
	var output = make(map[string][]dto.OrderHistory)
	for _, o := range orders {
		output[o.CreatedAt.Format(constant.FeDateFormat)] = append(output[o.CreatedAt.Format(constant.FeDateFormat)], dto.OrderHistory{
			ID: o.ID,
			// OrderNo:         o.OrderNo,
			// CreatedAt:       o.CreatedAt.Format(constant.FeDatetimeFormat),
			// Total:           o.Total.StringFixed(2),
			// ProductCount:    o.ProductCount,
			// TransactionType: o.TransactionType,
			// HasRefund:       o.HasRefund,
		})
	}
	// Convert map keys to slice of structs with sortable time.Time objects
	var sortedDates []time.Time
	for dateStr := range output {
		date, err := time.Parse(constant.FeDateFormat, dateStr)
		if err != nil {
			err = fmt.Errorf("error parsing date %s: %v", dateStr, err)
			resp = dto.FailedHttpResponse(err, nil)
			return
		}
		sortedDates = append(sortedDates, date)
	}
	// Sort the time indices
	sort.Slice(sortedDates, func(i, j int) bool {
		return sortedDates[i].After(sortedDates[j])
	})
	for _, date := range sortedDates {
		dateStr := date.Format("02-01-2006")
		respData = append(respData, dto.OrderHistoriesResponse{
			Date: util.DateFormatBahasa(date),
			Data: output[dateStr],
		})
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data pesanan", res)
	return
}

func (h OrderHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID pesanan tidak valid"), nil)
		return
	}

	data, refundHistory, err := h.Services.Order.FindByID(c, cast.ToUint(ID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	products := []dto.OrderProductResponse{}
	providerMerchant := new(dto.ProviderMerchantEmbed)
	if data.ProviderMerchantID.Valid {
		providerMerchant = &dto.ProviderMerchantEmbed{
			ID:   data.ProviderMerchant.ID,
			Code: data.ProviderMerchant.Code,
			Name: data.ProviderMerchant.Name,
		}
	} else {
		providerMerchant = nil
	}
	reference := new(dto.OrderReference)
	refundInfo := new(dto.RefundInfo)
	refundProduct := []dto.OrderProductResponse{}
	if data.TransactionType == constant.OrderTransactionTypeRefund {
		refundProducts, errGetRefundOrder := h.Services.Order.FindOrderProductsByOrderID(c, data.ReferenceOrderID)
		if errGetRefundOrder != nil {
			resp = dto.FailedHttpResponse(errGetRefundOrder, nil)
			return
		}
		for _, rp := range refundProducts {
			if rp.IsRefund {
				itemPrice := rp.SellingPriceCarton
				if rp.DiscountPrice.GreaterThan(decimal.Zero) {
					itemPrice = rp.DiscountPrice
				}
				refundProduct = append(refundProduct, dto.OrderProductResponse{
					ID:                 rp.ID,
					ItemCode:           rp.ItemCode,
					Barcode:            rp.Barcode,
					ItemShortName:      rp.ItemShortName,
					ItemLongName:       rp.ItemLongName,
					SalesUnit:          rp.SalesUnit,
					TaxCategory:        rp.TaxCategory,
					TaxValue:           rp.TaxValue,
					SellingPriceCarton: rp.SellingPriceCarton.StringFixed(2), // Format string dengan dua angka desimal
					SellingPricePack:   rp.SellingPricePack.StringFixed(2),
					SellingPricePcs:    rp.SellingPricePcs.StringFixed(2),
					DiscountType:       rp.DiscountType,
					DiscountPrice:      rp.DiscountPrice.StringFixed(2),
					Qty:                rp.Qty.String(),
					TotalPrice:         rp.TotalPrice.StringFixed(2),
					TotalDiscount:      rp.TotalDiscount.StringFixed(2),
					TotalTax:           rp.TotalTax.StringFixed(2),
					IsVoid:             rp.IsVoid,
					IsRefund:           rp.IsRefund,
					RefundQty:          rp.RefundQty.String(),
					RefundPrice:        itemPrice.Mul(rp.RefundQty).StringFixed(2),
				})
			}
		}
		reference = &dto.OrderReference{
			ID:        data.Reference.ID,
			OrderNo:   data.Reference.OrderNo,
			CreatedAt: data.Reference.CreatedAt.Format(constant.FeDatetimeFormat),
		}
		refundInfo = &dto.RefundInfo{
			CustomerName:        refundHistory.CustomerName,
			CustomerPhoneNumber: refundHistory.CustomerPhoneNumber,
			CustomerAddress:     refundHistory.CustomerAddress,
			Note:                refundHistory.Note,
		}
	} else {
		reference = nil
		refundInfo = nil
	}
	for _, d := range data.Products {
		products = append(products, dto.OrderProductResponse{
			ID:                 d.ID,
			ItemCode:           d.ItemCode,
			Barcode:            d.Barcode,
			ItemShortName:      d.ItemShortName,
			ItemLongName:       d.ItemLongName,
			SalesUnit:          d.SalesUnit,
			TaxCategory:        d.TaxCategory,
			TaxValue:           d.TaxValue,
			SellingPriceCarton: d.SellingPriceCarton.StringFixed(2),
			SellingPricePack:   d.SellingPricePack.StringFixed(2),
			SellingPricePcs:    d.SellingPricePcs.StringFixed(2),
			DiscountType:       d.DiscountType,
			DiscountPrice:      d.DiscountPrice.StringFixed(2),
			Qty:                d.Qty.String(),
			TotalPrice:         d.TotalPrice.StringFixed(2),
			TotalDiscount:      d.TotalDiscount.StringFixed(2),
			TotalTax:           d.TotalTax.StringFixed(2),
			IsVoid:             d.IsVoid,
			IsRefund:           d.IsRefund,
			RefundQty:          d.RefundQty.String(),
		})
	}
	dataResp := dto.OrderDetailResponse{
		ID:                   data.ID,
		OrderNo:              data.OrderNo,
		Total:                data.Total.StringFixed(2),
		TotalDiscount:        data.TotalDiscount.StringFixed(2),
		NetValue:             data.NetValue.StringFixed(2),
		TotalReceived:        data.TotalReceived.StringFixed(2),
		BalancePaid:          data.BalancePaid.StringFixed(2),
		InclusiveBillAmount:  data.InclusiveBillAmount.StringFixed(2),
		InclusiveTotalTax:    data.InclusiveTotalTax.StringFixed(2),
		NonTaxableBillAmount: data.NonTaxableBillAmount.StringFixed(2),
		BankRefno:            data.BankRefno.String,
		BankCardNo:           data.BankCardNo.String,
		QrID:                 data.QrID.String,
		CustomerPhoneNumber:  data.CustomerPhoneNumber.String,
		CreatedAt:            data.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserOrder{
			ID:         data.UserCreate.ID,
			FullName:   data.UserCreate.FullName,
			Status:     data.UserCreate.Status,
			EmployeeID: data.UserCreate.EmployeeID,
			RoleName:   data.UserCreate.Role.Name,
		},
		Products:         products,
		ProviderMerchant: providerMerchant,
		PaymentMethod: dto.PaymentMethodEmbed{
			ID:   data.PaymentMethod.ID,
			Code: data.PaymentMethod.Code,
			Name: data.PaymentMethod.Name,
		},
		Store: dto.StoreEmbed{
			ID:          data.Store.ID,
			Name:        data.Store.Name,
			StoreCode:   data.Store.StoreCode,
			Address:     data.Store.Address,
			City:        data.Store.City,
			Province:    data.Store.Province,
			ZipCode:     data.Store.ZipCode.String,
			PhoneNumber: data.Store.PhoneNumber,
			WaNumber:    data.Store.WaNumber,
		},
		TransactionType: data.TransactionType,
		HasRefund:       data.HasRefund,
		Reference:       reference,
		RefundInfo:      refundInfo,
		RefundProducts:  refundProduct,
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan pesanan", dataResp)
	return
}

func (h OrderHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.OrderFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	orders, count, err := h.Services.Order.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.OrderResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data pesanan", res)
		return
	}

	for _, data := range orders {
		respData = append(respData, dto.OrderResponse{
			ID:   data.ID,
			Code: data.OrderNo,
			Customer: dto.CustomerEmbed{
				ID:      data.Customer.ID,
				Name:    data.Customer.Nama,
				Address: data.Customer.Alamat,
			},
			OrderDate:  data.OrderDate.Format(constant.FeDateFormat),
			Status:     data.Status,
			GrandTotal: data.GrandTotal,
			Discount:   0,
			Shipping: dto.ShippingEmbed{
				ID:   data.Shipping.ID,
				Name: data.Shipping.Name,
				Code: data.Shipping.Code,
			},
			ShippingFee: data.ShippingFee,
			// KekuranganDeposit:    data.KekuranganDeposit,
			// PenggunaanDeposit:    data.PenggunaanDeposit,
			KekuranganSdhDibayar: data.KekuranganSudahBayar, // lunas
			StatusPayment:        "lunas",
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
	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data pesanan", res)
	return
}

func (h OrderHandler) ReportOrder(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.OrderFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	orders, count, err := h.Services.Order.FindReportOrder(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.ReportAllResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data laporan order", res)
		return
	}

	for _, data := range orders {
		respData = append(respData, dto.ReportAllResponse{
			ID:          data.ID,
			ProductCode: data.OrderNo,
			// ProductName: data.Product.Name,
			// Qty:         data.Qty,
			// Pack:        data.Pack,
			// Roll:        data.Roll,
		})
	}
	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data laporan order", res)
	return
}

func (h OrderHandler) ExportIritel(c echo.Context) error {
	var err error
	filter := new(dto.OrderFilter)

	if err = c.Bind(filter); err != nil {
		return util.ErrBindRequest()
	}

	fileName, filePath, err := h.Services.Order.ExportIritelXls(c, filter)
	if err != nil {
		return err
	}
	defer func() {
		os.Remove(filePath)
	}()
	return c.Attachment(filePath, fileName)
}

func (h OrderHandler) Export(c echo.Context) error {
	var err error
	filter := new(dto.OrderFilter)

	if err = c.Bind(filter); err != nil {
		return util.ErrBindRequest()
	}

	fileName, filePath, err := h.Services.Order.Export(c, filter)
	if err != nil {
		return err
	}
	defer func() {
		os.Remove(filePath)
	}()
	return c.Attachment(filePath, fileName)
}

func (h OrderHandler) VoidAuthorization(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.LoginRequest)

	if err = c.Bind(req); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	err = h.Services.Order.VoidAuthorization(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Otorisasi void produk berhasil", nil)
	return
}

func (h OrderHandler) Refund(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.RefundRequest)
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

	order, err := h.Services.Order.Refund(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	dataResp := dto.CreateOrderResponse{
		ID: order.ID,
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil melakukan refund pesanan", dataResp)
	return
}
