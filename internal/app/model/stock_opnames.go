package model

import (
	"database/sql"
	"gorm.io/gorm"
	"time"
)

type StockOpnames struct {
	gorm.Model
	StoreID         uint
	StockOpnameDate time.Time
	Status          string
	CreatedBy       uint
	UpdatedBy       uint
	DeletedBy       sql.NullInt64
	UserCreate      User                  `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate      User                  `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete      User                  `gorm:"foreignKey:ID;references:DeletedBy"`
	Products        []StockOpnameProducts `gorm:"foreignKey:StockOpnameID"`
	Store           Store                 `gorm:"foreignKey:ID;references:StoreID"`
}

func (a *StockOpnames) TableName() string {
	return "stock_opnames"
}

func (m *StockOpnames) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
