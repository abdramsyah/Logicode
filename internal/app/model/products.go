package model

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Products struct {
	gorm.Model
	ItemCode           string
	ProductName        string
	CategoryProduct    string
	SupplierCode       string
	Stock              int
	PurchasePrice      decimal.Decimal
	SellingPriceCarton decimal.Decimal
	SellingPricePack   decimal.Decimal
	SellingPricePcs    decimal.Decimal
	QuantityInCarton   int
	QuantityInPack     int
	QuantityInPcs      int
	Expired            time.Time
	CartonToPack       int
	PackToQuantity     int
	// Foreign keys
	Supplier   Supplier `gorm:"foreignKey:Kode;references:SupplierCode"`
	CreatedBy  uint
	UpdatedBy  uint
	DeletedBy  sql.NullInt64
	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy"`

	StockInCarton   int
	StockInPack     int
	StockInQuantity int
}

// TableName sets the insert table name for this struct type
func (m *Products) TableName() string {
	return "products"
}
