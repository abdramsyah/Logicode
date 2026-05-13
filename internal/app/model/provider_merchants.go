package model

import (
	"database/sql"

	"gorm.io/gorm"
)

type ProviderMerchants struct {
	gorm.Model
	Name       string
	Code       string
	Saldo      string
	IsDefault  *bool
	Status     string
	CreatedBy  uint
	UpdatedBy  uint
	DeletedBy  sql.NullInt64
	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy"`
}
