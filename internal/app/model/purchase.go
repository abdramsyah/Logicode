package model

import (
	"database/sql"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)


type Purchase struct {
	gorm.Model
	Code                 string                     `gorm:"type:varchar(25);not null;unique" json:"code"`
	SupplierCode         string                     `gorm:"type:varchar(15);not null" json:"supplier_code"`
	Supplier             Supplier                   `gorm:"foreignKey:SupplierCode;references:Kode" json:"supplier"`
	KodeKas              uint                       `gorm:"type:varchar(15);not null" json:"kode_kas"`
	Keterangan           *string                    `gorm:"type:varchar(50);default:null" json:"keterangan"`
	Diskon               decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"diskon"`
	Tax                  decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"tax"`
	Quantity             decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"quantity"`
	Lunas                *bool                      `gorm:"type:boolean;default:null" json:"lunas"`
	Hutang               decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"hutang"`
	Po                   *bool                      `gorm:"type:boolean;default:false" json:"po"`
	JasaKirim            *int                       `gorm:"type:varchar(50);default:null" json:"jasa_kirim"`
	BiayaKirim           decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"biaya_kirim"`
	GrandTotal           decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"grand_total"`
	KekuranganDeposit    decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"kekurangan_deposit"`
	PenggunaanDeposit    decimal.Decimal            `gorm:"type:decimal(15,2);default:0.00" json:"penggunaan_deposit"`
	KekuranganSudahBayar *bool                      `gorm:"type:boolean;default:false" json:"kekurangan_sudah_bayar"`
	Status               string                     `gorm:"type:varchar(20);default:'pending'" json:"status"` // pending, processing, completed, cancelled
	CreatedBy            uint                       `json:"created_by"`
	UpdatedBy            uint                       `json:"updated_by"`
	DeletedBy            sql.NullInt64              `json:"deleted_by"`
	ProductPurchase      []PurchaseProductHistories `gorm:"foreignKey:PurchaseID" json:"purchase_products,omitempty"`
	ProviderMerchants    ProviderMerchants          `gorm:"foreignKey:KodeKas" json:"kode_kas_embed,omitempty"`
	Shipping             Shipping                   `gorm:"foreignKey:JasaKirim" json:"shipping_embed,omitempty"`
	OrderHistories       []PurchaseOrderHistory     `gorm:"foreignKey:PurchaseID" json:"order_histories,omitempty"`

	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy" json:"user_create"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy" json:"user_update"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy" json:"user_delete"`
}

// TableName sets the insert table name for this struct type
func (m *Purchase) TableName() string {
	return "purchases"
}

// AfterDelete handles the logic to update the deleted_by field after deletion
func (m *Purchase) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}

type PurchaseOrderHistory struct {
	gorm.Model
	PurchaseID uint   `gorm:"not null" json:"purchase_id"`
	Status     string `gorm:"type:varchar(20);not null" json:"status"`
	Notes      string `gorm:"type:text" json:"notes"`
	CreatedBy  uint   `json:"created_by"`
	UpdatedBy  uint   `json:"updated_by"`

	Purchase   Purchase `gorm:"foreignKey:PurchaseID" json:"purchase,omitempty"`
	UserCreate User     `gorm:"foreignKey:ID;references:CreatedBy" json:"user_create"`
	UserUpdate User     `gorm:"foreignKey:ID;references:UpdatedBy" json:"user_update"`
}

// TableName sets the insert table name for this struct type
func (m *PurchaseOrderHistory) TableName() string {
	return "purchase_order_histories"
}
