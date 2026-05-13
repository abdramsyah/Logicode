package model

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductHistories struct {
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
}

type PurchaseProductHistories struct {
	gorm.Model
	ItemCode        string
	ProductName     string
	CategoryProduct string
	SupplierCode    string
	Stock           int
	PurchasePrice   decimal.Decimal
	// SellingPriceKarton decimal.Decimal
	// SellingPricePack   decimal.Decimal
	// SellingPricePcs    decimal.Decimal
	Expired      time.Time
	CartonToPack int
	PackToPcs    int
	// Foreign keys
	Supplier   Supplier `gorm:"foreignKey:Kode;references:SupplierCode"`
	CreatedBy  uint
	UpdatedBy  uint
	DeletedBy  sql.NullInt64
	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy"`

	StockInCarton    int
	StockInPack      int
	StockInQuantity  int
	QuantityInCarton int
	QuantityInPack   int
	QuantityInPcs    int

	PurchaseID uint     `json:"purchase_id"`
	Purchase   Purchase `gorm:"foreignKey:PurchaseID;references:ID" json:"purchase"`
	Product    Products `gorm:"foreignKey:ItemCode;references:ItemCode" json:"product"`
}
