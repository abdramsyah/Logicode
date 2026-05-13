package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
	"retail-pos-be/internal/app/constant"
	"retail-pos-be/internal/app/util"
)

type StockOpnameFilter struct {
	StoreID *uint   `query:"store_id"`
	Date    *string `query:"date"`
}

type StockOpnameProductFilter struct {
	ItemCode                *string `query:"item_code"`
	Barcode                 *string `query:"barcode"`
	ItemShortName           *string `query:"item_short_name"`
	StockOpnameID           *uint
	FirstCalculationStatus  *string `query:"first_calculation_status"`
	SecondCalculationStatus *string `query:"second_calculation_status"`
}

type StockOpnameResponse struct {
	ID        uint       `json:"id"`
	Date      string     `json:"date"`
	Store     StoreEmbed `json:"store"`
	Status    string     `json:"status"`
	CreatedAt string     `json:"created_at"`
	CreatedBy UserAct    `json:"created_by"`
}

type StockOpnameProductResponse struct {
	ID                                       uint                                          `json:"id"`
	OrgCode                                  string                                        `json:"org_code"`
	ItemCode                                 string                                        `json:"item_code"`
	Barcode                                  string                                        `json:"barcode"`
	ItemShortName                            string                                        `json:"item_short_name"`
	ItemLongName                             string                                        `json:"item_long_name"`
	SalesUnit                                string                                        `json:"sales_unit"`
	SellingPrice                             string                                        `json:"selling_price"`
	StockIretailStorage                      string                                        `json:"stock_iretail_storage"`
	StockIretailDisplay                      string                                        `json:"stock_iretail_display"`
	StockIretailOnline                       string                                        `json:"stock_iretail_online"`
	StockIretailTotal                        string                                        `json:"stock_iretail_total"`
	StockFirstCalculationDisplay             string                                        `json:"stock_first_calculation_display"`
	StockFirstCalculationDisplayVarianQty    string                                        `json:"stock_first_calculation_display_varian_qty"`
	StockFirstCalculationDisplayVarianPrice  string                                        `json:"stock_first_calculation_display_varian_price"`
	StockFirstCalculationStorage             string                                        `json:"stock_first_calculation_storage"`
	StockFirstCalculationStorageVarianQty    string                                        `json:"stock_first_calculation_storage_varian_qty"`
	StockFirstCalculationStorageVarianPrice  string                                        `json:"stock_first_calculation_storage_varian_price"`
	StockFirstCalculationOnline              string                                        `json:"stock_first_calculation_online"`
	StockFirstCalculationOnlineVarianQty     string                                        `json:"stock_first_calculation_online_varian_qty"`
	StockFirstCalculationOnlineVarianPrice   string                                        `json:"stock_first_calculation_online_varian_price"`
	StockFirstCalculationTotal               string                                        `json:"stock_first_calculation_total"`
	StockFirstCalculationVarian              string                                        `json:"stock_first_calculation_varian"`
	StockFirstCalculationTotalPrice          string                                        `json:"stock_first_calculation_total_price"`
	StockFirstCalculationStatus              string                                        `json:"stock_first_calculation_status"`
	StockSecondCalculationDisplay            string                                        `json:"stock_second_calculation_display"`
	StockSecondCalculationDisplayVarianQty   string                                        `json:"stock_second_calculation_display_varian_qty"`
	StockSecondCalculationDisplayVarianPrice string                                        `json:"stock_second_calculation_display_varian_price"`
	StockSecondCalculationStorage            string                                        `json:"stock_second_calculation_storage"`
	StockSecondCalculationStorageVarianQty   string                                        `json:"stock_second_calculation_storage_varian_qty"`
	StockSecondCalculationStorageVarianPrice string                                        `json:"stock_second_calculation_storage_varian_price"`
	StockSecondCalculationOnline             string                                        `json:"stock_second_calculation_online"`
	StockSecondCalculationOnlineVarianQty    string                                        `json:"stock_second_calculation_online_varian_qty"`
	StockSecondCalculationOnlineVarianPrice  string                                        `json:"stock_second_calculation_online_varian_price"`
	StockSecondCalculationTotal              string                                        `json:"stock_second_calculation_total"`
	StockSecondCalculationVarian             string                                        `json:"stock_second_calculation_varian"`
	StockSecondCalculationTotalPrice         string                                        `json:"stock_second_calculation_total_price"`
	StockSecondCalculationStatus             string                                        `json:"stock_second_calculation_status"`
	Department                               string                                        `json:"department"`
	Calculation                              []StockOpnameProductCalculationSimpleResponse `json:"calculation"`
}

type UploadStockOpnameRequest struct {
	StoreID string `tag:"Store ID"`
	Date    string `tag:"Date"`
}

func (r UploadStockOpnameRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.StoreID,
			validation.Required),
		validation.Field(&r.Date,
			validation.Required, validation.By(util.IsValidDateFormat)),
	)
}

type CreateStockOpnameProductRequest struct {
	OrganizationCode    string          `json:"organization_code" tag:"Organization Code"`
	ItemCode            string          `json:"item_code" tag:"Item Code"`
	Barcode             string          `json:"barcode" tag:"Barcode"`
	ItemShortName       string          `json:"item_short_name" tag:"Item Short Name"`
	ItemLongName        string          `json:"item_long_name" tag:"Item Long Name"`
	SalesUnit           string          `json:"sales_unit" tag:"Sales Unit"`
	SellingPrice        decimal.Decimal `json:"selling_price" tag:"Selling Price"`
	StockIretailStorage decimal.Decimal `json:"stock_iretail_storage" tag:"Stock iRetail Storage"`
	StockIretailDisplay decimal.Decimal `json:"stock_iretail_display" tag:"Stock iRetail Display"`
	StockIretailOnline  decimal.Decimal `json:"stock_iretail_online" tag:"Stock iRetail Online"`
	Department          string          `json:"department" tag:"Department"`
}

type StockOpnameProductSimpleResponse struct {
	ID            uint   `json:"id"`
	OrgCode       string `json:"org_code"`
	ItemCode      string `json:"item_code"`
	Barcode       string `json:"barcode"`
	ItemShortName string `json:"item_short_name"`
	ItemLongName  string `json:"item_long_name"`
	SalesUnit     string `json:"sales_unit"`
	SellingPrice  string `json:"selling_price"`
	Department    string `json:"department"`
}

func (r CreateStockOpnameProductRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.OrganizationCode,
			validation.Required),
		validation.Field(&r.ItemCode,
			validation.Required),
		validation.Field(&r.Barcode,
			validation.Required),
		validation.Field(&r.ItemShortName,
			validation.Required),
		validation.Field(&r.ItemLongName,
			validation.Required),
		validation.Field(&r.SalesUnit,
			validation.Required),
		validation.Field(&r.SellingPrice,
			validation.Required),
		validation.Field(&r.StockIretailStorage,
			validation.Required),
		validation.Field(&r.StockIretailDisplay,
			validation.Required),
		validation.Field(&r.Department,
			validation.Required),
	)
}

type AddProductCountRequest struct {
	StockOpnameProductID uint            `json:"stock_opname_product_id" tag:"ID Produk"`
	Location             string          `json:"location" tag:"Lokasi"`
	Area                 string          `json:"area" tag:"Area"`
	Qty                  decimal.Decimal `json:"qty" tag:"Quantity"`
}

func (r AddProductCountRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.StockOpnameProductID,
			validation.Required),
		validation.Field(&r.Location, validation.In(constant.StockOpnameCalculationLocationDisplay, constant.StockOpnameCalculationLocationStorage, constant.StockOpnameCalculationLocationOnline),
			validation.Required),
		validation.Field(&r.Area,
			validation.Required),
		validation.Field(&r.Qty,
			validation.Required),
	)
}

type UpdateProductCountRequest struct {
	ID     uint            `json:"id" tag:"ID"`
	Qty    decimal.Decimal `json:"qty" tag:"Quantity"`
	Action string          `json:"action" tag:"Aksi"`
}

func (r UpdateProductCountRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.ID,
			validation.Required),
		validation.Field(&r.Qty,
			validation.Required),
		validation.Field(&r.Action,
			validation.Required, validation.In(constant.UpdateProductCountActionAdd, constant.UpdateProductCountActionUpdate)),
	)
}

type StockOpnameProductCalculationResponse struct {
	ID                 uint                             `json:"id"`
	StockOpnameProduct StockOpnameProductSimpleResponse `json:"stock_opname_product"`
	Location           string                           `json:"location"`
	Area               string                           `json:"area"`
	Qty                string                           `json:"qty"`
	Session            string                           `json:"session"`
}

type StockOpnameProductCalculationSimpleData struct {
	ID       uint   `json:"id"`
	Location string `json:"location"`
	Area     string `json:"area"`
	Qty      string `json:"qty"`
	Session  string `json:"session"`
}

type StockOpnameProductCalculationSimpleResponse struct {
	Session string                                    `json:"session"`
	Data    []StockOpnameProductCalculationSimpleData `json:"data"`
}

type StockOpnameProductDetailResponse struct {
	StockOpnameProductResponse
	Calculation []StockOpnameProductCalculationSimpleResponse `json:"calculation"`
}

type ExportIRitailStockOpnameRequest struct {
	StockOpnameID uint   `json:"stock_opname_id" tag:"ID Stok Opname"`
	RefDocNo      string `json:"ref_doc_no" tag:"Ref Doc No"`
}

func (r ExportIRitailStockOpnameRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.StockOpnameID,
			validation.Required),
		validation.Field(&r.RefDocNo,
			validation.Required),
	)
}
