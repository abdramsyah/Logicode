package model

import (
	"database/sql"
	"retail-pos-be/internal/app/util"

	"gorm.io/gorm"
)

type Store struct {
	gorm.Model
	Name        string
	StoreCode   string
	Address     string
	CreatedBy   uint
	UpdatedBy   uint
	DeletedBy   sql.NullInt64
	UserCreate  User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate  User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete  User `gorm:"foreignKey:ID;references:DeletedBy"`
	City        string
	Province    string
	ZipCode     sql.NullString
	Status      string
	PhoneNumber string
	WaNumber    string
}

func (m *Store) BeforeDelete(tx *gorm.DB) (err error) {
	result := tx.Where("store_id = ?", m.ID).Find(&User{})
	if result.RowsAffected > 0 {
		err = util.ErrDataRelatedToOtherData()
	}
	return
}

func (m *Store) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
