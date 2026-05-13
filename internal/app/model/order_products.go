package model

import "github.com/shopspring/decimal"

type OrderProducts struct {
	ID                 uint
	OrderID            uint
	ItemCode           string
	Barcode            string
	ItemShortName      string
	ItemLongName       string
	SalesUnit          string
	TaxCategory        string
	TaxValue           int
	SellingPriceCarton decimal.Decimal
	SellingPricePack   decimal.Decimal
	SellingPricePcs    decimal.Decimal
	DiscountType       string
	DiscountPrice      decimal.Decimal
	Qty                decimal.Decimal
	TotalPrice         decimal.Decimal
	TotalDiscount      decimal.Decimal
	TotalTax           decimal.Decimal
	IsVoid             bool
	IsRefund           bool
	RefundQty          decimal.Decimal
}

func (a *OrderProducts) TableName() string {
	return "order_products"
}
