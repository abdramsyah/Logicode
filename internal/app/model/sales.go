package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// Sales Model
type Sales struct {
	gorm.Model
	Code         string    `gorm:"uniqueIndex"`
	Name         string    `validate:"required"`
	Nik          string    `validate:"required"`
	NPWP         string    `validate:"omitempty"`
	Alamat       string    `validate:"omitempty"`
	Telp         string    `validate:"omitempty"`
	Divisi       string    `validate:"omitempty"`
	NoRekening   string    `validate:"omitempty"`
	BankName     string    `validate:"omitempty"`
	StartWorking time.Time `validate:"omitempty"`
	CreatedBy    uint
	UpdatedBy    uint
	DeletedBy    sql.NullInt64
	UserCreate   User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate   User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete   User `gorm:"foreignKey:ID;references:DeletedBy"`
}

// TableName sets the insert table name for this struct type
func (a *Sales) TableName() string {
	return "sales"
}

// AfterDelete hook function after deleting records.
func (m *Sales) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id= ? ", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return

}
