package model

import (
	"github.com/shopspring/decimal"
	"time"
)

type RefundHistories struct {
	ID                  uint
	OrderID             uint
	ReferenceOrderID    uint
	CustomerName        string
	CustomerPhoneNumber string
	CustomerAddress     string
	Note                string
	RefundAmount        decimal.Decimal
	BalancePaid         decimal.Decimal
	CreatedAt           time.Time
	CreatedBy           uint
	UserCreate          User `gorm:"foreignKey:ID;references:CreatedBy"`
}

func (a *RefundHistories) TableName() string {
	return "refund_histories"
}
