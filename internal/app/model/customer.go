package model

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	gorm.Model
	Kode               string  `json:"kode"`
	Nama               string  `json:"nama" validate:"required"`     // Required field
	Alamat             string  `json:"alamat" validate:"required"`   // Required field
	MaxPiutang         float64 `json:"max_piutang" validate:"min=0"` // Non-negative value
	Area               string  `json:"area"`
	Email              string  `json:"email" validate:"email"` // Email format validation
	Telp               string  `json:"telp"`
	Kota               string  `json:"kota"`
	KodeSales          string  `json:"kode_sales""`                   // Default value can be handled in service layer
	Sales              string  `json:"sales" validate:"default=UMUM"` // Default value can be handled in service layer
	Nonpwp             string  `json:"nonpwp"`
	NIK                string  `json:"nik"`
	Nofax              string  `json:"nofax"`
	NamaToko           string  `json:"nama_toko"`
	PelangganKenaPajak bool    `json:"pelanggan_kena_pajak"`
	NamaPemilik        string  `json:"nama_pemilik"`
	// Audit fields for tracking who created/updated/deleted the record
	CreatedBy uint          `gorm:"not null"`
	UpdatedBy uint          `gorm:"not null"`
	DeletedBy sql.NullInt64 // Nullable for soft delete scenarios

	UserCreate User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete User `gorm:"foreignKey:ID;references:DeletedBy"`
}

// TableName sets the insert table name for this struct type
func (c *Customer) TableName() string {
	return "customer"
}

// AfterDelete is a GORM hook that updates the deleted_by field after a record is deleted.
func (c *Customer) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(c).Unscoped().Where("id = ?", c.ID).Update("deleted_by", c.DeletedBy.Int64).Error
	return
}

// Branch Model
type Branch struct {
	gorm.Model
	Kode               string          `json:"kode"`
	Nama               string          `json:"nama"`
	Alamat             string          `json:"alamat"`
	MaxPiutang         sql.NullFloat64 `json:"max_piutang"`
	SaldoPiutang       sql.NullFloat64 `json:"saldo_piutang"`
	Nonpwp             string          `json:"nonpwp"`
	PelangganKenaPajak string          `json:"pelanggan_kena_pajak"`
	Link               string          `json:"link"`
	CreatedBy          uint
	UpdatedBy          uint
	DeletedBy          sql.NullInt64
	UserCreate         User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate         User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete         User `gorm:"foreignKey:ID;references:DeletedBy"`
}

// TableName sets the insert table name for this struct type
func (a *Branch) TableName() string {
	return "branch"
}

func (m *Branch) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}

// Member Model
type Member struct {
	gorm.Model
	Nama               string          `json:"nama"`
	Alamat             string          `json:"alamat"`
	TglLahir           *time.Time      `json:"tgl_lahir"` // date type
	Agama              string          `json:"agama"`
	Pekerjaan          string          `json:"pekerjaan"`
	JenisID            string          `json:"jenis_id"`
	NoID               string          `json:"no_id"`
	NoTelp             string          `json:"no_telp"`
	IDKartu            string          `json:"id_kartu"`
	NoKartu            string          `json:"no_kartu"`
	Area               string          `json:"area"`
	Expired            *time.Time      `json:"expired"` // date type
	Point              sql.NullFloat64 `json:"point"`
	SaldoPiutang       sql.NullFloat64 `json:"saldo_piutang"`
	Komisi             sql.NullFloat64 `json:"komisi"`
	MaxPiutang         sql.NullFloat64 `json:"max_piutang"`
	Email              string          `json:"email"`
	Tampil             bool            `json:"tampil"`
	Sisa               sql.NullFloat64 `json:"sisa"`
	Referal            string          `json:"referal"`
	PelangganKenaPajak bool            `json:"pelanggan_kena_pajak"`
	Nonpwp             string          `json:"nonpwp"`
	CreatedBy          uint
	UpdatedBy          uint
	DeletedBy          sql.NullInt64
	UserCreate         User `gorm:"foreignKey:ID;references:CreatedBy"`
	UserUpdate         User `gorm:"foreignKey:ID;references:UpdatedBy"`
	UserDelete         User `gorm:"foreignKey:ID;references:DeletedBy"`
}

// TableName sets the insert table name for this struct type
func (a *Member) TableName() string {
	return "member"
}

func (m *Member) AfterDelete(tx *gorm.DB) (err error) {
	err = tx.Model(m).Unscoped().Where("id = ?", m.ID).Update("deleted_by", m.DeletedBy.Int64).Error
	return
}
