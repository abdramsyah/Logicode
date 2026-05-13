package util

import "github.com/shopspring/decimal"

func PPN11Calculation(amount decimal.Decimal) (result decimal.Decimal) {
	result = amount.Mul(decimal.NewFromInt(100)).Div(decimal.NewFromInt(111))
	result = result.Mul(decimal.NewFromInt(11)).Div(decimal.NewFromInt(100))
	return
}
