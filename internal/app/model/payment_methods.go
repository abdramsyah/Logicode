package model

import (
	"database/sql"

	"gorm.io/gorm"
)

type PaymentMethod struct {
	gorm.Model
	Code        string
	Name        string
	Description sql.NullString
	Status      string
	CreatedBy   uint
	UpdatedBy   uint
	DeletedBy   sql.NullInt64
	UserCreate  User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate  User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete  User `gorm:"foreignKey:ID;references:DeletedBy"`
	// ProviderMerchants []ProviderMerchants `gorm:"foreignKey:PaymentMethodID"`
}

// TableName sets the insert table name for this struct type
func (a *PaymentMethod) TableName() string {
	return "payment_methods"
}

func (m *PaymentMethod) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
