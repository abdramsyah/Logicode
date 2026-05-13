package model

import "github.com/shopspring/decimal"

type PendingTransactionProducts struct {
	ID                   uint
	PendingTransactionID uint
	ItemCode             string
	Barcode              string
	ItemShortName        string
	ItemLongName         string
	SalesUnit            string
	TaxCategory          string
	TaxValue             int
	SellingPrice         decimal.Decimal
	DiscountType         string
	DiscountPrice        decimal.Decimal
	Qty                  decimal.Decimal
	TotalPrice           decimal.Decimal
	TotalDiscount        decimal.Decimal
	TotalTax             decimal.Decimal
}

func (a *PendingTransactionProducts) TableName() string {
	return "pending_transaction_products"
}
