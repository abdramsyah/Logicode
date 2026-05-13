package model

import (
	"fmt"
	"time"

	"github.com/guregu/null"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Orders struct {
	ID         uint
	OrderNo    string
	CustomerID uint
	Customer   Customer

	Total                decimal.Decimal
	TotalDiscount        decimal.Decimal
	NetValue             decimal.Decimal
	TotalReceived        decimal.Decimal
	BalancePaid          decimal.Decimal
	InclusiveBillAmount  decimal.Decimal
	InclusiveTotalTax    decimal.Decimal
	NonTaxableBillAmount decimal.Decimal
	PaymentMethodID      uint
	StoreID              uint
	ProviderMerchantID   null.Int
	BankRefno            null.String
	QrisRaw              null.String
	BankCardNo           null.String
	QrID                 null.String `gorm:"column:qr_id;type:VARCHAR;size:128;" json:"qr_id"`
	CustomerPhoneNumber  null.String `gorm:"column:customer_phone_number;type:VARCHAR;size:20;" json:"customer_phone_number"`
	CreatedAt            time.Time
	CreatedBy            uint
	UserCreate           User              `gorm:"foreignKey:ID;references:CreatedBy"`
	Store                Store             `gorm:"foreignKey:ID;references:StoreID"`
	PaymentMethod        PaymentMethod     `gorm:"foreignKey:ID;references:PaymentMethodID"`
	ProviderMerchant     ProviderMerchants `gorm:"foreignKey:ID;references:ProviderMerchantID"`
	Products             []OrderProducts   `gorm:"foreignKey:OrderID"`
	IsExported           bool
	PendingTransactionID uint
	TransactionType      string
	ReferenceOrderID     uint
	HasRefund            bool
	Reference            *Orders `gorm:"foreignKey:ReferenceOrderID"`
}

type OrdersNew struct {
	ID              uint            `gorm:"primaryKey;autoIncrement"`
	OrderNo         string          `gorm:"type:varchar(25);unique;not null"` // Kode unik order
	CustomerID      uint            `gorm:"not null"`                         // ID pelanggan
	OrderDate       time.Time       `gorm:"not null"`                         // Tanggal order
	Status          string          `gorm:"type:varchar(15);not null"`        // Status pesanan
	PaymentMethodID uint            `gorm:"type:varchar(15);not null" json:"kode_kas"`
	TotalAmount     decimal.Decimal `gorm:"type:decimal(15,2);not null"`     // Total sebelum diskon, pajak, dll.
	Discount        decimal.Decimal `gorm:"type:decimal(15,2);default:0.00"` // Diskon pada pesanan
	Tax             decimal.Decimal `gorm:"type:decimal(15,2);default:0.00"` // Pajak pada pesanan
	ShippingFee     decimal.Decimal `gorm:"type:decimal(15,2);default:0.00"` // Biaya pengiriman
	GrandTotal      decimal.Decimal `gorm:"type:decimal(15,2);not null"`     // Total akhir
	ShippingAddress string          `gorm:"type:varchar(255);not null"`      // Alamat pengiriman
	Notes           string          `gorm:"type:varchar(500)"`               // Catatan tambahan
	ShippingID      uint            `gorm:"type:varchar(255);not null"`
	CreatedAt       time.Time       `gorm:"autoCreateTime"` // Waktu pembuatan
	UpdatedAt       time.Time       `gorm:"autoUpdateTime"` // Waktu pembaruan
	DeletedAt       gorm.DeletedAt  `gorm:"index"`          // Soft delete
	CreatedBy       uint            // ID user yang membuat pesanan
	UpdatedBy       uint            // ID user yang memperbarui pesanan

	KekuranganDeposit    decimal.Decimal `gorm:"type:decimal(15,2);default:0.00" json:"kekurangan_deposit"`
	PenggunaanDeposit    decimal.Decimal `gorm:"type:decimal(15,2);default:0.00" json:"penggunaan_deposit"`
	KekuranganSudahBayar *bool           `gorm:"type:boolean;default:false" json:"kekurangan_sudah_bayar"`

	PaymentMethod PaymentMethod `gorm:"foreignKey:PaymentMethodID" json:"payment_method_embed,omitempty"`
	// ProviderMerchants ProviderMerchants `gorm:"foreignKey:PaymentMethod" json:"kode_kas_embed,omitempty"`
	Shipping Shipping `gorm:"foreignKey:ShippingID" json:"shipping_embed,omitempty"`
	Customer Customer `gorm:"foreignKey:CustomerID" json:"customer_embed,omitempty"`

	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy" json:"user_create"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy" json:"user_update"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy" json:"user_delete"`
}

func (a *OrdersNew) TableName() string {
	return "orders"
}

func (a *Orders) TableName() string {
	return "orders"
}

func (a *Orders) AfterCreate(tx *gorm.DB) (err error) {
	orderNo := "TDN" + fmt.Sprintf("%010d", a.ID)
	tx.Model(a).Update("order_no", orderNo)
	return
}

// type OrderHistory struct {
// 	ID              uint
// 	OrderNo         string
// 	CreatedAt       time.Time
// 	Total           decimal.Decimal
// 	ProductCount    uint
// 	TransactionType string
// 	HasRefund       bool
// }

type OrderHistory struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	OrderID   uint           `gorm:"not null" json:"order_id"`
	Status    string         `gorm:"type:varchar(15);not null" json:"status"` // pending, processing, shipped, delivered, cancelled
	Notes     string         `gorm:"type:text" json:"notes"`
	CreatedAt time.Time      `gorm:"autoCreateTime"` // Waktu pembuatan
	UpdatedAt time.Time      `gorm:"autoUpdateTime"` // Waktu pembaruan
	DeletedAt gorm.DeletedAt `gorm:"index"`          // Soft delete
	CreatedBy uint           // ID user yang membuat history
	UpdatedBy uint           // ID user yang memperbarui history

	Order      OrdersNew `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	UserCreate User      `gorm:"foreignKey:ID;references:CreatedBy" json:"user_create"`
	UserUpdate User      `gorm:"foreignKey:ID;references:UpdatedBy" json:"user_update"`
}

// TableName sets the insert table name for this struct type
func (m *OrderHistory) TableName() string {
	return "order_histories"
}
