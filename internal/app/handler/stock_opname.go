package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/spf13/cast"
	"go.uber.org/zap"
	"net/http"
	"os"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/dto"
	"retail-pos-be/internal/app/util"
)

type StockOpnameHandler struct {
	HandlerOption
}

func (h StockOpnameHandler) Upload(c echo.Context) (resp dto.HttpResponse) {
	err := h.Services.StockOpname.Upload(c)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Upload produk stock opname berhasil", nil)
	return
}

func (h StockOpnameHandler) Find(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.StockOpnameFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	data, count, err := h.Services.StockOpname.Find(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.StockOpnameResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data stock opname", res)
		return
	}

	for _, d := range data {
		stockOpname := dto.StockOpnameResponse{
			ID:   d.ID,
			Date: d.StockOpnameDate.Format(constant.FeDateFormat),
			Store: dto.StoreEmbed{
				ID:          d.Store.ID,
				StoreCode:   d.Store.StoreCode,
				Name:        d.Store.Name,
				Address:     d.Store.Address,
				City:        d.Store.City,
				Province:    d.Store.Province,
				ZipCode:     d.Store.ZipCode.String,
				PhoneNumber: d.Store.PhoneNumber,
				WaNumber:    d.Store.WaNumber,
			},
			Status:    d.Status,
			CreatedAt: d.CreatedAt.Format(constant.FeDatetimeFormat),
			CreatedBy: dto.UserAct{
				ID:       d.UserCreate.ID,
				FullName: d.UserCreate.FullName,
				Status:   d.UserCreate.Status,
			},
		}
		respData = append(respData, stockOpname)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data stock opname", res)
	return
}

func (h StockOpnameHandler) FindProducts(c echo.Context) (resp dto.HttpResponse) {
	pConfig := util.GeneratePaginateConfig(c)
	filter := new(dto.StockOpnameProductFilter)

	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	stockOpnameIDStr := c.Param("stockOpnameID")
	if stockOpnameIDStr == "" {
		err := util.ErrRequestValidation("ID stock opname tidak boleh kosong")
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stockOpnameID := cast.ToUint(stockOpnameIDStr)
	filter.StockOpnameID = &stockOpnameID
	data, count, err := h.Services.StockOpname.FindProducts(c, pConfig, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := []dto.StockOpnameProductResponse{}
	res := commons.PaginateResponse{
		List:  respData,
		Count: count,
	}
	if count == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk stock opname", res)
		return
	}

	for _, d := range data {
		stockIretailTotal := d.StockIretailStorage.Add(d.StockIretailDisplay).Add(d.StockIretailOnline)
		stockFirstCalculationTotal := d.StockFirstCalculationDisplay.Add(d.StockFirstCalculationStorage).Add(d.StockFirstCalculationOnline)
		stockFirstCalculationVarian := stockFirstCalculationTotal.Sub(stockIretailTotal)
		stockSecondCalculationTotal := d.StockSecondCalculationDisplay.Add(d.StockSecondCalculationStorage).Add(d.StockSecondCalculationOnline)
		stockSecondCalculationVarian := stockSecondCalculationTotal.Sub(stockIretailTotal)
		product := dto.StockOpnameProductResponse{
			ID:                                       d.ID,
			OrgCode:                                  d.OrgCode,
			ItemCode:                                 d.ItemCode,
			Barcode:                                  d.Barcode,
			ItemShortName:                            d.ItemShortName,
			ItemLongName:                             d.ItemLongName,
			SalesUnit:                                d.SalesUnit,
			SellingPrice:                             d.SellingPrice.StringFixed(2),
			StockIretailStorage:                      d.StockIretailStorage.String(),
			StockIretailDisplay:                      d.StockIretailDisplay.String(),
			StockIretailOnline:                       d.StockIretailOnline.String(),
			StockIretailTotal:                        stockIretailTotal.String(),
			StockFirstCalculationDisplay:             d.StockFirstCalculationDisplay.String(),
			StockFirstCalculationDisplayVarianQty:    d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).String(),
			StockFirstCalculationDisplayVarianPrice:  d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationStorage:             d.StockFirstCalculationStorage.String(),
			StockFirstCalculationStorageVarianQty:    d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).String(),
			StockFirstCalculationStorageVarianPrice:  d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationOnline:              d.StockFirstCalculationOnline.String(),
			StockFirstCalculationOnlineVarianQty:     d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).String(),
			StockFirstCalculationOnlineVarianPrice:   d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationTotal:               stockFirstCalculationTotal.String(),
			StockFirstCalculationVarian:              stockFirstCalculationVarian.String(),
			StockFirstCalculationTotalPrice:          stockFirstCalculationVarian.Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationDisplay:            d.StockSecondCalculationDisplay.String(),
			StockSecondCalculationDisplayVarianQty:   d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).String(),
			StockSecondCalculationDisplayVarianPrice: d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationStorage:            d.StockSecondCalculationStorage.String(),
			StockSecondCalculationStorageVarianQty:   d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).String(),
			StockSecondCalculationStorageVarianPrice: d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationOnline:             d.StockSecondCalculationOnline.String(),
			StockSecondCalculationOnlineVarianQty:    d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).String(),
			StockSecondCalculationOnlineVarianPrice:  d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationTotal:              stockSecondCalculationTotal.String(),
			StockSecondCalculationVarian:             stockSecondCalculationVarian.String(),
			StockSecondCalculationTotalPrice:         stockSecondCalculationVarian.Mul(d.SellingPrice).StringFixed(2),
			Department:                               d.Department,
		}
		mapCalculationData := map[string][]dto.StockOpnameProductCalculationSimpleData{}
		for _, cl := range d.Calculations {
			mapCalculationData[cl.Session] = append(mapCalculationData[cl.Session], dto.StockOpnameProductCalculationSimpleData{
				ID:       cl.ID,
				Location: cl.Location,
				Area:     cl.Area,
				Qty:      cl.Qty.String(),
				Session:  cl.Session,
			})
		}
		calculations := []dto.StockOpnameProductCalculationSimpleResponse{}
		for i, m := range mapCalculationData {
			calculations = append(calculations, dto.StockOpnameProductCalculationSimpleResponse{
				Session: i,
				Data:    m,
			})
		}
		product.Calculation = calculations
		product.StockFirstCalculationStatus = util.GetCalculationStatusByVarian(stockFirstCalculationVarian)
		product.StockSecondCalculationStatus = util.GetCalculationStatusByVarian(stockSecondCalculationVarian)
		respData = append(respData, product)
	}

	res.List = respData
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk stock opname", res)
	return
}

func (h StockOpnameHandler) FindCalculationByAreaAndProductID(c echo.Context) (resp dto.HttpResponse) {
	productID := c.Param("ID")
	if productID == "" {
		err := util.ErrRequestValidation("ID produk tidak boleh kosong")
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	area := c.Param("areaName")
	if area == "" {
		err := util.ErrRequestValidation("Area tidak boleh kosong")
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stockOpnameProductCalculation, err := h.Services.StockOpname.FindCalculationByAreaAndProductID(c, area, cast.ToUint(productID))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	respData := dto.StockOpnameProductCalculationResponse{
		ID:       stockOpnameProductCalculation.ID,
		Location: stockOpnameProductCalculation.Location,
		Area:     stockOpnameProductCalculation.Area,
		Qty:      stockOpnameProductCalculation.Qty.String(),
		Session:  stockOpnameProductCalculation.Session,
		StockOpnameProduct: dto.StockOpnameProductSimpleResponse{
			ID:            stockOpnameProductCalculation.StockOpnameProduct.ID,
			OrgCode:       stockOpnameProductCalculation.StockOpnameProduct.OrgCode,
			ItemCode:      stockOpnameProductCalculation.StockOpnameProduct.ItemCode,
			Barcode:       stockOpnameProductCalculation.StockOpnameProduct.Barcode,
			ItemShortName: stockOpnameProductCalculation.StockOpnameProduct.ItemShortName,
			ItemLongName:  stockOpnameProductCalculation.StockOpnameProduct.ItemLongName,
			SalesUnit:     stockOpnameProductCalculation.StockOpnameProduct.SalesUnit,
			SellingPrice:  stockOpnameProductCalculation.StockOpnameProduct.SellingPrice.StringFixed(2),
			Department:    stockOpnameProductCalculation.StockOpnameProduct.Department,
		},
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk stock opname", respData)
	return
}

func (h StockOpnameHandler) AddProductCount(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.AddProductCountRequest)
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

	err = h.Services.StockOpname.AddProductCount(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusCreated, "", "Berhasil menambahkan data", nil)
	return
}

func (h StockOpnameHandler) UpdateStatusStockOpname(c echo.Context) (resp dto.HttpResponse) {
	IDStr := c.Param("ID")
	if IDStr == "" {
		err := util.ErrRequestValidation("ID stock opname tidak boleh kosong")
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	err := h.Services.StockOpname.UpdateStatusStockOpname(c, cast.ToUint(IDStr))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbaharui status stock opname", nil)
	return
}

func (h StockOpnameHandler) UpdateProductCount(c echo.Context) (resp dto.HttpResponse) {
	var err error
	req := new(dto.UpdateProductCountRequest)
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

	err = h.Services.StockOpname.UpdateProductCount(c, req)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil memperbarui data", nil)
	return
}

func (h StockOpnameHandler) FindStockOpnameProductByID(c echo.Context) (resp dto.HttpResponse) {
	IDStr := c.Param("ID")
	if IDStr == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID produk tidak boleh kosong"), nil)
		return
	}
	product, err := h.Services.StockOpname.FindStockOpnameProductByID(c, cast.ToUint(IDStr))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stockIretailTotal := product.StockIretailStorage.Add(product.StockIretailDisplay).Add(product.StockIretailOnline)
	stockFirstCalculationTotal := product.StockFirstCalculationDisplay.Add(product.StockFirstCalculationStorage).Add(product.StockFirstCalculationOnline)
	stockFirstCalculationVarian := stockFirstCalculationTotal.Sub(stockIretailTotal)
	stockSecondCalculationTotal := product.StockSecondCalculationDisplay.Add(product.StockSecondCalculationStorage).Add(product.StockSecondCalculationOnline)
	stockSecondCalculationVarian := stockSecondCalculationTotal.Sub(stockIretailTotal)
	stockOpnameProductResponse := dto.StockOpnameProductResponse{
		ID:                                       product.ID,
		OrgCode:                                  product.OrgCode,
		ItemCode:                                 product.ItemCode,
		Barcode:                                  product.Barcode,
		ItemShortName:                            product.ItemShortName,
		ItemLongName:                             product.ItemLongName,
		SalesUnit:                                product.SalesUnit,
		SellingPrice:                             product.SellingPrice.StringFixed(2),
		StockIretailStorage:                      product.StockIretailStorage.String(),
		StockIretailDisplay:                      product.StockIretailDisplay.String(),
		StockIretailOnline:                       product.StockIretailOnline.String(),
		StockIretailTotal:                        stockIretailTotal.String(),
		StockFirstCalculationDisplay:             product.StockFirstCalculationDisplay.String(),
		StockFirstCalculationDisplayVarianQty:    product.StockFirstCalculationDisplay.Sub(product.StockIretailDisplay).String(),
		StockFirstCalculationDisplayVarianPrice:  product.StockFirstCalculationDisplay.Sub(product.StockIretailDisplay).Mul(product.SellingPrice).StringFixed(2),
		StockFirstCalculationStorage:             product.StockFirstCalculationStorage.String(),
		StockFirstCalculationStorageVarianQty:    product.StockFirstCalculationStorage.Sub(product.StockIretailStorage).String(),
		StockFirstCalculationStorageVarianPrice:  product.StockFirstCalculationStorage.Sub(product.StockIretailStorage).Mul(product.SellingPrice).StringFixed(2),
		StockFirstCalculationOnline:              product.StockFirstCalculationOnline.String(),
		StockFirstCalculationOnlineVarianQty:     product.StockFirstCalculationOnline.Sub(product.StockIretailOnline).String(),
		StockFirstCalculationOnlineVarianPrice:   product.StockFirstCalculationOnline.Sub(product.StockIretailOnline).Mul(product.SellingPrice).StringFixed(2),
		StockFirstCalculationTotal:               stockFirstCalculationTotal.String(),
		StockFirstCalculationVarian:              stockFirstCalculationVarian.String(),
		StockFirstCalculationTotalPrice:          stockFirstCalculationVarian.Mul(product.SellingPrice).StringFixed(2),
		StockSecondCalculationDisplay:            product.StockSecondCalculationDisplay.String(),
		StockSecondCalculationDisplayVarianQty:   product.StockSecondCalculationDisplay.Sub(product.StockIretailDisplay).String(),
		StockSecondCalculationDisplayVarianPrice: product.StockSecondCalculationDisplay.Sub(product.StockIretailDisplay).Mul(product.SellingPrice).StringFixed(2),
		StockSecondCalculationStorage:            product.StockSecondCalculationStorage.String(),
		StockSecondCalculationStorageVarianQty:   product.StockSecondCalculationStorage.Sub(product.StockIretailStorage).String(),
		StockSecondCalculationStorageVarianPrice: product.StockSecondCalculationStorage.Sub(product.StockIretailStorage).Mul(product.SellingPrice).StringFixed(2),
		StockSecondCalculationOnline:             product.StockSecondCalculationOnline.String(),
		StockSecondCalculationOnlineVarianQty:    product.StockSecondCalculationOnline.Sub(product.StockIretailOnline).String(),
		StockSecondCalculationOnlineVarianPrice:  product.StockSecondCalculationOnline.Sub(product.StockIretailOnline).Mul(product.SellingPrice).StringFixed(2),
		StockSecondCalculationTotal:              stockSecondCalculationTotal.String(),
		StockSecondCalculationVarian:             stockSecondCalculationVarian.String(),
		StockSecondCalculationTotalPrice:         stockSecondCalculationVarian.Mul(product.SellingPrice).StringFixed(2),
		Department:                               product.Department,
	}
	stockOpnameProductResponse.StockFirstCalculationStatus = util.GetCalculationStatusByVarian(stockFirstCalculationVarian)
	stockOpnameProductResponse.StockSecondCalculationStatus = util.GetCalculationStatusByVarian(stockSecondCalculationVarian)
	mapCalculationData := map[string][]dto.StockOpnameProductCalculationSimpleData{}
	for _, cl := range product.Calculations {
		mapCalculationData[cl.Session] = append(mapCalculationData[cl.Session], dto.StockOpnameProductCalculationSimpleData{
			ID:       cl.ID,
			Location: cl.Location,
			Area:     cl.Area,
			Qty:      cl.Qty.String(),
			Session:  cl.Session,
		})
	}
	calculations := []dto.StockOpnameProductCalculationSimpleResponse{}
	for i, m := range mapCalculationData {
		calculations = append(calculations, dto.StockOpnameProductCalculationSimpleResponse{
			Session: i,
			Data:    m,
		})
	}
	respData := dto.StockOpnameProductDetailResponse{
		StockOpnameProductResponse: stockOpnameProductResponse,
		Calculation:                calculations,
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk", respData)
	return
}

func (h StockOpnameHandler) FindAllProducts(c echo.Context) (resp dto.HttpResponse) {
	filter := new(dto.StockOpnameProductFilter)
	if err := c.Bind(filter); err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	stockOpnameIDStr := c.Param("stockOpnameID")
	if stockOpnameIDStr == "" {
		err := util.ErrRequestValidation("ID stock opname tidak boleh kosong")
		resp = dto.FailedHttpResponse(err, nil)
		return
	}
	stockOpnameID := cast.ToUint(stockOpnameIDStr)
	filter.StockOpnameID = &stockOpnameID
	data, err := h.Services.StockOpname.FindAllProducts(c, filter)
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	res := []dto.StockOpnameProductResponse{}
	if len(data) == 0 {
		resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk stock opname", res)
		return
	}

	for _, d := range data {
		stockIretailTotal := d.StockIretailStorage.Add(d.StockIretailDisplay).Add(d.StockIretailOnline)
		stockFirstCalculationTotal := d.StockFirstCalculationDisplay.Add(d.StockFirstCalculationStorage).Add(d.StockFirstCalculationOnline)
		stockFirstCalculationVarian := stockFirstCalculationTotal.Sub(stockIretailTotal)
		stockSecondCalculationTotal := d.StockSecondCalculationDisplay.Add(d.StockSecondCalculationStorage).Add(d.StockSecondCalculationOnline)
		stockSecondCalculationVarian := stockSecondCalculationTotal.Sub(stockIretailTotal)
		product := dto.StockOpnameProductResponse{
			ID:                                       d.ID,
			OrgCode:                                  d.OrgCode,
			ItemCode:                                 d.ItemCode,
			Barcode:                                  d.Barcode,
			ItemShortName:                            d.ItemShortName,
			ItemLongName:                             d.ItemLongName,
			SalesUnit:                                d.SalesUnit,
			SellingPrice:                             d.SellingPrice.StringFixed(2),
			StockIretailStorage:                      d.StockIretailStorage.String(),
			StockIretailDisplay:                      d.StockIretailDisplay.String(),
			StockIretailOnline:                       d.StockIretailOnline.String(),
			StockIretailTotal:                        stockIretailTotal.String(),
			StockFirstCalculationDisplay:             d.StockFirstCalculationDisplay.String(),
			StockFirstCalculationDisplayVarianQty:    d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).String(),
			StockFirstCalculationDisplayVarianPrice:  d.StockFirstCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationStorage:             d.StockFirstCalculationStorage.String(),
			StockFirstCalculationStorageVarianQty:    d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).String(),
			StockFirstCalculationStorageVarianPrice:  d.StockFirstCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationOnline:              d.StockFirstCalculationOnline.String(),
			StockFirstCalculationOnlineVarianQty:     d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).String(),
			StockFirstCalculationOnlineVarianPrice:   d.StockFirstCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2),
			StockFirstCalculationTotal:               stockFirstCalculationTotal.String(),
			StockFirstCalculationVarian:              stockFirstCalculationVarian.String(),
			StockFirstCalculationTotalPrice:          stockFirstCalculationVarian.Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationDisplay:            d.StockSecondCalculationDisplay.String(),
			StockSecondCalculationDisplayVarianQty:   d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).String(),
			StockSecondCalculationDisplayVarianPrice: d.StockSecondCalculationDisplay.Sub(d.StockIretailDisplay).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationStorage:            d.StockSecondCalculationStorage.String(),
			StockSecondCalculationStorageVarianQty:   d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).String(),
			StockSecondCalculationStorageVarianPrice: d.StockSecondCalculationStorage.Sub(d.StockIretailStorage).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationOnline:             d.StockSecondCalculationOnline.String(),
			StockSecondCalculationOnlineVarianQty:    d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).String(),
			StockSecondCalculationOnlineVarianPrice:  d.StockSecondCalculationOnline.Sub(d.StockIretailOnline).Mul(d.SellingPrice).StringFixed(2),
			StockSecondCalculationTotal:              stockSecondCalculationTotal.String(),
			StockSecondCalculationVarian:             stockSecondCalculationVarian.String(),
			StockSecondCalculationTotalPrice:         stockSecondCalculationVarian.Mul(d.SellingPrice).StringFixed(2),
			Department:                               d.Department,
		}
		mapCalculationData := map[string][]dto.StockOpnameProductCalculationSimpleData{}
		for _, cl := range d.Calculations {
			mapCalculationData[cl.Session] = append(mapCalculationData[cl.Session], dto.StockOpnameProductCalculationSimpleData{
				ID:       cl.ID,
				Location: cl.Location,
				Area:     cl.Area,
				Qty:      cl.Qty.String(),
				Session:  cl.Session,
			})
		}
		calculations := []dto.StockOpnameProductCalculationSimpleResponse{}
		for i, m := range mapCalculationData {
			calculations = append(calculations, dto.StockOpnameProductCalculationSimpleResponse{
				Session: i,
				Data:    m,
			})
		}
		product.StockFirstCalculationStatus = util.GetCalculationStatusByVarian(stockFirstCalculationVarian)
		product.StockSecondCalculationStatus = util.GetCalculationStatusByVarian(stockSecondCalculationVarian)
		product.Calculation = calculations
		res = append(res, product)
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data produk stock opname", res)
	return
}

func (h StockOpnameHandler) ExportIritel(c echo.Context) error {
	var err error
	filter := new(dto.ExportIRitailStockOpnameRequest)

	if err = c.Bind(filter); err != nil {
		return util.ErrBindRequest()
	}

	fileName, filePath, err := h.Services.StockOpname.ExportIritel(c, filter)
	if err != nil {
		return err
	}
	defer func() {
		os.Remove(filePath)
	}()
	return c.Attachment(filePath, fileName)
}

func (h StockOpnameHandler) Export(c echo.Context) error {
	var err error
	filter := new(dto.StockOpnameProductFilter)

	if err = c.Bind(filter); err != nil {
		return util.ErrBindRequest()
	}
	stockOpnameIDStr := c.Param("stockOpnameID")
	if stockOpnameIDStr == "" {
		err = util.ErrRequestValidation("ID stock opname tidak boleh kosong")
		return err
	}
	stockOpnameID := cast.ToUint(stockOpnameIDStr)
	filter.StockOpnameID = &stockOpnameID
	fileName, filePath, err := h.Services.StockOpname.Export(c, filter)
	if err != nil {
		return err
	}
	defer func() {
		os.Remove(filePath)
	}()
	return c.Attachment(filePath, fileName)
}

func (h StockOpnameHandler) FindByID(c echo.Context) (resp dto.HttpResponse) {
	IDStr := c.Param("ID")
	if IDStr == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID stock opname tidak boleh kosong"), nil)
		return
	}
	stockOpname, err := h.Services.StockOpname.FindByID(c, cast.ToUint(IDStr))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	dataResp := dto.StockOpnameResponse{
		ID:     stockOpname.ID,
		Date:   stockOpname.StockOpnameDate.Format(constant.FeDateFormat),
		Status: stockOpname.Status,
		Store: dto.StoreEmbed{
			ID:          stockOpname.Store.ID,
			StoreCode:   stockOpname.Store.StoreCode,
			Name:        stockOpname.Store.Name,
			Address:     stockOpname.Store.Address,
			City:        stockOpname.Store.City,
			Province:    stockOpname.Store.Province,
			ZipCode:     stockOpname.Store.ZipCode.String,
			PhoneNumber: stockOpname.Store.PhoneNumber,
			WaNumber:    stockOpname.Store.WaNumber,
		},
		CreatedAt: stockOpname.CreatedAt.Format(constant.FeDatetimeFormat),
		CreatedBy: dto.UserAct{
			ID:       stockOpname.UserCreate.ID,
			FullName: stockOpname.UserCreate.FullName,
			Status:   stockOpname.UserCreate.Status,
		},
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil mendapatkan data stock opname", dataResp)
	return
}

func (h StockOpnameHandler) DeleteProductCount(c echo.Context) (resp dto.HttpResponse) {
	var err error
	IDStr := c.Param("ID")
	if IDStr == "" {
		resp = dto.FailedHttpResponse(util.ErrRequestValidation("ID tidak boleh kosong"), nil)
		return
	}

	err = h.Services.StockOpname.DeleteProductCount(c, cast.ToUint(IDStr))
	if err != nil {
		resp = dto.FailedHttpResponse(err, nil)
		return
	}

	resp = dto.SuccessHttpResponse(http.StatusOK, "", "Berhasil menghapus data", nil)
	return
}
