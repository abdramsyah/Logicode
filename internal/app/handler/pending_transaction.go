package handler

import (
	"fmt"
	"net/http"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
	"sort"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

type PendingTransactionHandler struct {
	HandlerOption
}

func (h PendingTransactionHandler) Create(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.PendingTransactionRequest)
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

	order, err := h.Services.PendingTransaction.Create(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	dataResp := dto.CreatePendingTransactionResponse{
		ID: order.ID,
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan transaksi tertunda", dataResp)
	return
}

func (h PendingTransactionHandler) FindPendingTransactionHistories(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.PendingTransactionHistoryFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	orders, count, err := h.Services.PendingTransaction.FindPendingTransactionHistories(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.PendingTransactionHistoriesResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data transaksi tertunda", res)
		return
	}
	var output = make(map[string][]dto.PendingTransactionHistory)
	for _, o := range orders {
		output[o.CreatedAt.Format(constant.FeDateFormat)] = append(output[o.CreatedAt.Format(constant.FeDateFormat)], dto.PendingTransactionHistory{
			ID:                  o.ID,
			CustomerPhoneNumber: o.CustomerPhoneNumber,
			CreatedAt:           o.CreatedAt.Format(constant.FeDatetimeFormat),
			Total:               o.Total.StringFixed(2),
			ProductCount:        o.ProductCount,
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
		respData = append(respData, dto.PendingTransactionHistoriesResponse{
			Date: util.DateFormatBahasa(date),
			Data: output[dateStr],
		})
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data transaksi tertunda", res)
	return
}

func (h PendingTransactionHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	paramID := c.Param("ID")
	ID, err := strconv.Atoi(paramID)
	if err != nil {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID transaksi tertunda tidak valid"), nil)
		return
	}

	data, err := h.Services.PendingTransaction.FindByID(c, cast.ToUint(ID))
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
	for _, d := range data.Products {
		products = append(products, dto.OrderProductResponse{
			ID:            d.ID,
			ItemCode:      d.ItemCode,
			Barcode:       d.Barcode,
			ItemShortName: d.ItemShortName,
			ItemLongName:  d.ItemLongName,
			SalesUnit:     d.SalesUnit,
			TaxCategory:   d.TaxCategory,
			TaxValue:      d.TaxValue,
			// SellingPrice:  d.SellingPrice.StringFixed(2),
			DiscountType:  d.DiscountType,
			DiscountPrice: d.DiscountPrice.StringFixed(2),
			Qty:           d.Qty.String(),
			TotalPrice:    d.TotalPrice.StringFixed(2),
			TotalDiscount: d.TotalDiscount.StringFixed(2),
			TotalTax:      d.TotalTax.StringFixed(2),
		})
	}
	dataResp := dto.PendingTransactionDetailResponse{
		ID:                  data.ID,
		Total:               data.Total.StringFixed(2),
		TotalDiscount:       data.TotalDiscount.StringFixed(2),
		NetValue:            data.NetValue.StringFixed(2),
		TotalReceived:       data.TotalReceived.StringFixed(2),
		BalancePaid:         data.BalancePaid.StringFixed(2),
		BankRefno:           data.BankRefno.String,
		BankCardNo:          data.BankCardNo.String,
		QrID:                data.QrID.String,
		CustomerPhoneNumber: data.CustomerPhoneNumber.String,
		CreatedAt:           data.CreatedAt.Format(constant.FeDatetimeFormat),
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
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan transaksi tertunda", dataResp)
	return
}

func (h PendingTransactionHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.PendingTransactionFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	orders, count, err := h.Services.PendingTransaction.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.PendingTransactionResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data transaksi tertunda", res)
		return
	}

	for _, o := range orders {
		respData = append(respData, dto.PendingTransactionResponse{
			ID:                  o.ID,
			CustomerPhoneNumber: o.CustomerPhoneNumber.String,
			CreatedAt:           o.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       o.UserCreate.ID,
				FullName: o.UserCreate.FullName,
				Status:   o.UserCreate.Status,
			},
			PaymentMethod: dto.PaymentMethodEmbed{
				ID:   o.PaymentMethod.ID,
				Code: o.PaymentMethod.Code,
				Name: o.PaymentMethod.Name,
			},
			Store: dto.StoreEmbed{
				ID:          o.Store.ID,
				Name:        o.Store.Name,
				StoreCode:   o.Store.StoreCode,
				Address:     o.Store.Address,
				City:        o.Store.City,
				Province:    o.Store.Province,
				ZipCode:     o.Store.ZipCode.String,
				PhoneNumber: o.Store.PhoneNumber,
				WaNumber:    o.Store.WaNumber,
			},
			ProductCount: uint(len(o.Products)),
		})
	}
	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data transaksi tertunda", res)
	return
}

func (h PendingTransactionHandler) UpdateStatus(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.UpdateStatusPendingTransactionRequest)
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
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID transaksi tertunda tidak valid"), nil)
		return
	}

	err = h.Services.PendingTransaction.UpdateStatus(c, cast.ToUint(ID), req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui transaksi tertunda", nil)
	return
}
