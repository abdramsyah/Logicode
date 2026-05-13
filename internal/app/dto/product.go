package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

// ✅ Perbaikan JSON Tag dan Field
type CreateProductRequest struct {
	ItemCode           string  `json:"item_code" tag:"Item Code"`
	ProductName        string  `json:"product_name" tag:"Product Name"`
	CategoryProduct    string  `json:"category_product" tag:"Category Product"`
	SupplierCode       string  `json:"supplier_code" tag:"Supplier Code"`
	SellingPriceCarton float64 `json:"selling_price_carton" tag:"Selling Price Carton"`
	SellingPricePack   float64 `json:"selling_price_pack" tag:"Selling Price Pack"`
	SellingPricePcs    float64 `json:"selling_price_pcs" tag:"Selling Price Pcs"`
	CartonToPack       int     `json:"carton_to_pack" tag:"Carton To Pack"`
	PackToQuantity     int     `json:"pack_to_pcs" tag:"Pack To Quantity"`
	QuantityInCarton   int     `json:"quantity_in_carton" tag:"Quantity In Carton"`
	QuantityInPack     int     `json:"quantity_in_pack" tag:"Quantity In Pack"`
	QuantityInPcs      int     `json:"quantity_in_pcs" tag:"Quantity In Pcs"`
}

// ✅ Perbaikan Validasi
func (r CreateProductRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.ItemCode,
			validation.Required.Error("Item Code is required"),
			validation.Length(3, 20).Error("Item Code must be between 3 and 20 characters")),
		validation.Field(&r.ProductName,
			validation.Required.Error("Product Name is required")),
		validation.Field(&r.CategoryProduct,
			validation.Required.Error("Category Product is required")),
		validation.Field(&r.SupplierCode,
			validation.Required.Error("Supplier Code is required")),
		validation.Field(&r.SellingPriceCarton,
			validation.Required.Error("Selling Price Carton is required")),
		// validation.Field(&r.SellingPricePack,
		// 	validation.Required.Error("Selling Price Pack is required"),
		// 	validation.Min(r.SellingPriceCarton/float64(r.CartonToPack)+0.01).
		// 		Error("Selling Price Pack must be greater than SellingPriceCarton / CartonToPack")),
		// validation.Field(&r.SellingPricePcs,
		// 	validation.Required.Error("Selling Price Pcs is required"),
		// 	validation.Min(r.SellingPricePack/float64(r.PackToQuantity)+0.01).
		// Error("Selling Price Pcs must be greater than SellingPricePack / PackToQuantity")),
		validation.Field(&r.CartonToPack,
			validation.Required.Error("Carton To Pack is required"),
			validation.Min(1).Error("Carton To Pack must be at least 1")),
		validation.Field(&r.PackToQuantity,
			validation.Required.Error("Pack To Quantity is required"),
			validation.Min(1).Error("Pack To Quantity must be at least 1")),
	)
}

type ProductFilter struct {
	ItemCode        *string `query:"item_code"`
	ProductName     *string `query:"product_name"`
	Date            *string `query:"date"`
	Name            *string `query:"nama"`
	CategoryProduct *string `query:"category_product"`
}

type ProductJoinUserResponse struct {
	ID                 uint    `json:"id"`
	ItemCode           string  `json:"item_code"`
	ProductName        string  `json:"product_name"`
	CategoryProduct    string  `json:"category_product"`
	SupplierCode       string  `json:"supplier_code"`
	SupplierName       string  `json:"supplier_name"`
	Stock              int     `json:"stock"`
	PurchasePrice      string  `json:"purchase_price"`
	SellingPriceCarton string  `json:"selling_price_carton"`
	SellingPricePack   string  `json:"selling_price_pack"`
	SellingPricePcs    string  `json:"selling_price_pcs"`
	QuantityInCarton   int     `json:"quantity_in_carton"`
	QuantityInPack     int     `json:"quantity_in_pack"`
	QuantityInPcs      int     `json:"quantity_in_pcs"`
	Expired            string  `json:"expired"`
	CartonToPack       int     `json:"carton_to_pack"`
	PackToQuantity     int     `json:"pack_to_quantity"`
	CreatedAt          string  `json:"created_at"`
	CreatedBy          UserAct `json:"created_by"`
	UpdatedAt          string  `json:"updated_at"`
	UpdatedBy          UserAct `json:"updated_by"`
	TotalCarton        int     `json:"total_carton"`
	TotalPack          int     `json:"total_pack"`
	TotalQuantity      int     `json:"total_quantity"`
}

type ProductResponse struct {
	ID                 uint    `json:"id"`
	ItemCode           string  `json:"item_code"`
	ProductName        string  `json:"product_name"`
	CategoryProduct    string  `json:"category_product"`
	SupplierCode       string  `json:"supplier_code"`
	SupplierName       string  `json:"supplier_name"`
	Stock              int     `json:"stock"`
	PurchasePrice      string  `json:"purchase_price"`
	SellingPriceCarton string  `json:"selling_price_carton"`
	SellingPricePack   string  `json:"selling_price_pack"`
	SellingPricePcs    string  `json:"selling_price_pcs"`
	Expired            string  `json:"expired"`
	CartonToPack       int     `json:"carton_to_pack"`
	PackToQuantity     int     `json:"pack_to_quantity"`
	CreatedAt          string  `json:"created_at"`
	CreatedBy          UserAct `json:"created_by"`
	UpdatedAt          string  `json:"updated_at"`
	UpdatedBy          UserAct `json:"updated_by"`
	TotalCarton        int     `json:"total_carton"`
	TotalPack          int     `json:"total_pack"`
	TotalQuantity      int     `json:"total_quantity"`
}

type MobileProductResponse struct {
	Products []ProductResponse      `json:"products"`
	Promo    []PromoProductResponse `json:"promo"`
}

type OrderProductRequest struct {
	ID                 uint            `json:"id"`
	ItemCode           string          `json:"item_code"`
	Barcode            string          `json:"barcode"`
	ItemShortName      string          `json:"item_short_name"`
	ItemLongName       string          `json:"item_long_name"`
	SalesUnit          string          `json:"sales_unit"`
	TaxCategory        string          `json:"tax_category"`
	TaxValue           int             `json:"tax_value"`
	PurchasePrice      decimal.Decimal `json:"purchase_price"`
	SellingPriceCarton float64         `json:"selling_price_carton"`
	SellingPricePack   float64         `json:"selling_price_pack"`
	SellingPricePcs    float64         `json:"selling_price_pcs"`
	DiscountType       string          `json:"discount_type"`
	DiscountPrice      decimal.Decimal `json:"discount_price"`
	Qty                decimal.Decimal `json:"qty"`
	TotalPrice         decimal.Decimal `json:"total_price"`
	TotalDiscount      decimal.Decimal `json:"total_discount"`
	TotalTax           decimal.Decimal `json:"total_tax"`
	IsVoid             bool            `json:"is_void"`
}

func (r OrderProductRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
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
		validation.Field(&r.TaxCategory,
			validation.Required),
		validation.Field(&r.PurchasePrice,
			validation.Required),
		validation.Field(&r.SellingPriceCarton,
			validation.Required),
		validation.Field(&r.SellingPricePack,
			validation.Required),
		validation.Field(&r.SellingPricePcs,
			validation.Required),
		validation.Field(&r.Qty,
			validation.Required),
		validation.Field(&r.TotalPrice,
			validation.Required),
	)
}

type OrderProductResponse struct {
	ID            uint   `json:"id"`
	ItemCode      string `json:"item_code"`
	Barcode       string `json:"barcode"`
	ItemShortName string `json:"item_short_name"`
	ItemLongName  string `json:"item_long_name"`
	SalesUnit     string `json:"sales_unit"`
	TaxCategory   string `json:"tax_category"`
	TaxValue      int    `json:"tax_value"`
	PurchasePrice string `json:"purchase_price"`
	// SellingPrice       string  `json:"selling_price"`
	SellingPriceCarton string `json:"selling_price_carton"`
	SellingPricePack   string `json:"selling_price_pack"`
	SellingPricePcs    string `json:"selling_price_pcs"`
	DiscountType       string `json:"discount_type"`
	DiscountPrice      string `json:"discount_price"`
	Qty                string `json:"qty"`
	TotalPrice         string `json:"total_price"`
	TotalDiscount      string `json:"total_discount"`
	TotalTax           string `json:"total_tax"`
	IsVoid             bool   `json:"is_void"`
	IsRefund           bool   `json:"is_refund"`
	RefundQty          string `json:"refund_qty"`
	RefundPrice        string `json:"refund_price"`
	Stock              string `json:"stock"`
}

type PurchaseProductsRequest struct {
	ItemCode         string  `json:"item_code" tag:"Item Code"`
	ProductName      string  `json:"product_name" tag:"Product Name"`
	PurchasePrice    float64 `json:"purchase_price" tag:"Purchase Price"`
	Expired          string  `json:"expired" tag:"Expired"`
	CartonToPack     int     `json:"carton_to_pack" tag:"Carton To Pack"`
	PackToPcs        int     `json:"pack_to_pcs" tag:"Pack To Pcs"`
	QuantityInCarton int     `json:"quantity_in_carton" tag:"Quantity In Carton"`
	QuantityInPack   int     `json:"quantity_in_pack" tag:"Quantity In Pack"`
	QuantityInPcs    int     `json:"quantity_in_pcs" tag:"Quantity In Pcs"`
}

func (r PurchaseProductsRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.ItemCode,
			validation.Required.Error("Item Code is required")),
		validation.Field(&r.PurchasePrice,
			validation.Required.Error("Purchase Price is required")),
		validation.Field(&r.Expired,
			validation.Required.Error("Expired date is required")),
		validation.Field(&r.CartonToPack,
			validation.Required.Error("Carton To Pack is required")),
		validation.Field(&r.PackToPcs,
			validation.Required.Error("Pack To Pcs is required")),
		validation.Field(&r.QuantityInCarton,
			validation.Required.Error("Quantity Carton is required")),
		validation.Field(&r.QuantityInPack,
			validation.Required.Error("Quantity Pack is required")),
		validation.Field(&r.QuantityInPcs,
			validation.Required.Error("Quantity in Pcs is required")),
	)
}
