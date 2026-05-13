package model

import (
	"time"

	"github.com/guregu/null"
	"github.com/shopspring/decimal"
)

type PendingTransactions struct {
	ID                  uint
	Total               decimal.Decimal
	TotalDiscount       decimal.Decimal
	NetValue            decimal.Decimal
	TotalReceived       decimal.Decimal
	BalancePaid         decimal.Decimal
	PaymentMethodID     uint
	StoreID             uint
	ProviderMerchantID  null.Int
	BankRefno           null.String
	QrisRaw             null.String
	BankCardNo          null.String
	QrID                null.String `gorm:"column:qr_id;type:VARCHAR;size:128;" json:"qr_id"`
	CustomerPhoneNumber null.String `gorm:"column:customer_phone_number;type:VARCHAR;size:20;" json:"customer_phone_number"`
	Status              string
	CallbackStatus      string
	CreatedAt           time.Time
	CreatedBy           uint
	UpdatedAt           time.Time
	UpdatedBy           uint
	UserCreate          User                         `gorm:"foreignKey:ID;references:CreatedBy"`
	Store               Store                        `gorm:"foreignKey:ID;references:StoreID"`
	PaymentMethod       PaymentMethod                `gorm:"foreignKey:ID;references:PaymentMethodID"`
	ProviderMerchant    ProviderMerchants            `gorm:"foreignKey:ID;references:ProviderMerchantID"`
	Products            []PendingTransactionProducts `gorm:"foreignKey:PendingTransactionID"`
}

func (a *PendingTransactions) TableName() string {
	return "pending_transactions"
}

type PendingTransactionHistory struct {
	ID                  uint
	CustomerPhoneNumber string
	CreatedAt           time.Time
	Total               decimal.Decimal
	ProductCount        uint
}
