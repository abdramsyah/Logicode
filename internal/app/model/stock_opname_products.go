package model

import "github.com/shopspring/decimal"

type StockOpnameProducts struct {
	ID                            uint
	OrgCode                       string
	StockOpnameID                 uint
	ItemCode                      string
	Barcode                       string
	ItemShortName                 string
	ItemLongName                  string
	SalesUnit                     string
	SellingPrice                  decimal.Decimal
	StockIretailDisplay           decimal.Decimal
	StockIretailStorage           decimal.Decimal
	StockIretailOnline            decimal.Decimal
	Department                    string
	StockFirstCalculationDisplay  decimal.Decimal
	StockFirstCalculationStorage  decimal.Decimal
	StockFirstCalculationOnline   decimal.Decimal
	StockSecondCalculationDisplay decimal.Decimal
	StockSecondCalculationStorage decimal.Decimal
	StockSecondCalculationOnline  decimal.Decimal
	StockOpname                   StockOpnames                     `gorm:"foreignKey:ID;references:StockOpnameID"`
	Calculations                  []StockOpnameProductCalculations `gorm:"foreignKey:StockOpnameProductID"`
}

func (a *StockOpnameProducts) TableName() string {
	return "stock_opname_products"
}
