package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type CreatePromoProductData struct {
	ProductID          uint            `json:"product_id"`
	DiscountPrice      decimal.Decimal `json:"discount_price"`
	MinimumTransaction decimal.Decimal `json:"minimum_transaction"`
}

type CreatePromoProductRequest struct {
	Data []CreatePromoProductData `json:"data" tag:"Data"`
}

func (r CreatePromoProductRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Data,
			validation.Required),
	)
}

type UpdatePromoProductRequest struct {
	DiscountPrice      decimal.Decimal `json:"discount_price" tag:"Discount Price"`
	MinimumTransaction decimal.Decimal `json:"minimum_transaction" tag:"Minimum Transaction"`
}

func (r UpdatePromoProductRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.DiscountPrice,
			validation.Required),
		validation.Field(&r.MinimumTransaction,
			validation.Required),
	)
}

type PromoProductResponse struct {
	PromoID            uint   `json:"promo_id"`
	ProductID          uint   `json:"product_id"`
	ItemCode           string `json:"item_code"`
	Barcode            string `json:"barcode"`
	ItemShortName      string `json:"item_short_name"`
	ItemLongName       string `json:"item_long_name"`
	SalesUnit          string `json:"sales_unit"`
	TaxCategory        string `json:"tax_category"`
	TaxValue           int    `json:"tax_value"`
	TaxAmount          string `json:"tax_amount"`
	PurchasePrice      string `json:"purchase_price"`
	SellingPriceCarton string `json:"selling_price_carton"`
	SellingPricePack   string `json:"selling_price_pack"`
	SellingPricePcs    string `json:"selling_price_pcs"`
	DiscountType       string `json:"discount_type"`
	DiscountPrice      string `json:"discount_price"`
	MinimumTransaction string `json:"minimum_transaction"`
}

type PromoProductJoinUserResponse struct {
	PromoProductResponse
	CreatedAt string  `json:"created_at"`
	CreatedBy UserAct `json:"created_by"`
	UpdatedAt string  `json:"updated_at"`
	UpdatedBy UserAct `json:"updated_by"`
}
