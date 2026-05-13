package model

import (
	"database/sql"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type PromoProducts struct {
	gorm.Model
	ProductID          uint
	DiscountType       string
	DiscountPrice      decimal.Decimal
	MinimumTransaction decimal.Decimal
	CreatedBy          uint
	UpdatedBy          uint
	DeletedBy          sql.NullInt64
	Product            Products `gorm:"foreignKey:ID;references:ProductID"`
	UserCreate         User     `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate         User     `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete         User     `gorm:"foreignKey:ID;references:DeletedBy"`
}

func (a *PromoProducts) TableName() string {
	return "promo_products"
}

func (m *PromoProducts) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
