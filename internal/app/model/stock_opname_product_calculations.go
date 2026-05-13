package model

import (
	"github.com/guregu/null"
	"github.com/shopspring/decimal"
	"time"
)

type StockOpnameProductCalculations struct {
	ID                   uint
	StockOpnameProductID uint
	Location             string
	Area                 string
	Qty                  decimal.Decimal
	Session              string
	CreatedAt            time.Time
	CreatedBy            uint
	UpdatedAt            null.Time
	UpdatedBy            null.Int
	StockOpnameProduct   StockOpnameProducts `gorm:"foreignKey:ID;references:StockOpnameProductID"`
}

func (a *StockOpnameProductCalculations) TableName() string {
	return "stock_opname_product_calculations"
}
