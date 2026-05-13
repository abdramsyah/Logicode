package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// Supplier Model
type Supplier struct {
	gorm.Model
	Kode          string    `gorm:"uniqueIndex"`
	Nama          string    `validate:"required"`
	Alamat        string    `validate:"omitempty"`
	SaldoPiutang  float64   `validate:"omitempty"`
	TglSaldo      time.Time `validate:"omitempty"`
	Nomor         string    `validate:"omitempty"`
	Telp          string    `validate:"omitempty"`
	Fax           string    `validate:"omitempty"`
	Email         string    `validate:"omitempty,email"`
	NoNPWP        string    `validate:"omitempty"`
	Tampil        bool      `default:false`
	Kota          string    `validate:"omitempty"`
	SecondAddress string    `validate:"omitempty"`
	Contact       string    `validate:"omitempty"`
	SaldoDeposit  float64   `validate:"omitempty"`
	CreatedBy     uint
	UpdatedBy     uint
	DeletedBy     sql.NullInt64
	UserCreate    User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate    User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete    User `gorm:"foreignKey:ID;references:DeletedBy"`
}

// TableName sets the insert table name for this struct type
func (a *Supplier) TableName() string {
	return "supplier"
}

// AfterDelete hook function after deleting records.
func (m *Supplier) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id= ? ", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return

}
