package model

import (
	"database/sql"

	"gorm.io/gorm"
)

type Shipping struct {
	gorm.Model
	Code        string
	Name        string
	Description string
	IsActive    bool
	CreatedBy   uint
	UpdatedBy   uint
	DeletedBy   sql.NullInt64
	UserCreate  User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate  User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete  User `gorm:"foreignKey:ID;references:DeletedBy"`
	// ProviderMerchants []ProviderMerchants `gorm:"foreignKey:PaymentMethodID"`
}

// TableName sets the insert table name for this struct type
func (a *Shipping) TableName() string {
	return "shipping_services"
}

func (m *Shipping) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
