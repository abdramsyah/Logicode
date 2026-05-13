package util

import (
	"github.com/shopspring/decimal"
	"retail-pos-be/internal/app/constant"
)

func GetCalculationStatusByVarian(varian decimal.Decimal) (result string) {
	result = constant.StockOpnameProductStatusNol
	if varian.GreaterThan(decimal.Zero) {
		if varian.GreaterThan(decimal.NewFromFloat(0.25)) {
			result = constant.StockOpnameProductStatusPlus
		} else {
			result = constant.StockOpnameProductStatusAdjIn
		}
	} else if varian.LessThan(decimal.Zero) {
		if varian.LessThan(decimal.NewFromFloat(0.25)) {
			result = constant.StockOpnameProductStatusMinus
		} else {
			result = constant.StockOpnameProductStatusAdjOut
		}
	}
	return
}
