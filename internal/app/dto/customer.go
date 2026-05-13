package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type CustomerFilter struct {
	NamaPemilik *string `query:"nama_pemilik"`
	NamaToko    *string `query:"nama_toko"`
	Email       *string `query:"email"`
}

type CreateUpdateCustomerRequest struct {
	// Kode         string  `json:"kode"`
	Nama               string  `json:"nama" validate:"required"`
	Alamat             string  `json:"alamat" validate:"required"`
	MaxPiutang         float64 `json:"max_piutang" validate:"required,min=0"`
	Area               string  `json:"area"`
	Email              string  `json:"email" validate:"email"`
	Telp               string  `json:"telp"`
	Tampil             bool    `json:"tampil" validate:"oneof=True False"`
	Kota               string  `json:"kota"`
	DiskonPenjualan    float64 `json:"diskon_penjualan" validate:"min=0"`
	Sales              string  `json:"sales"`      // Handle default value in service
	KodeSales          string  `json:"kode_sales"` // Handle default value in service
	Nonpwp             string  `json:"nonpwp"`
	NIK                string  `json:"nik"`
	Nofax              string  `json:"nofax"`
	NamaToko           string  `json:"nama_toko"`
	PelangganKenaPajak bool    `json:"pelanggan_kena_pajak"`
	NamaPemilik        string  `json:"nama_pemilik"`
}

func (c CreateUpdateCustomerRequest) Validate() error {
	return validation.ValidateStruct(&c,
		// validation.Field(&c.Nama, validation.Required),
		validation.Field(&c.Alamat, validation.Required),
		// validation.Field(&c.MaxPiutang, validation.Required, validation.Min(0.0)),
		// validation.Field(&c.SaldoPiutang, validation.Required, validation.Min(0.0)),
		// validation.Field(&c.Password, validation.Required, validation.Length(6, 50)),
		// validation.Field(&c.TglLahir, validation.Required),
	)
}

type CustomerResponse struct {
	ID                 uint    `json:"id"`
	Kode               string  `json:"kode,omitempty"`
	Nama               string  `json:"nama,omitempty"`
	Alamat             string  `json:"alamat,omitempty"`
	MaxPiutang         float64 `json:"max_piutang,omitempty"`
	Area               string  `json:"area,omitempty"`
	Instansi           string  `json:"instansi,omitempty"`
	Pekerjaan          string  `json:"pekerjaan,omitempty"`
	Email              string  `json:"email,omitempty"`
	Telp               string  `json:"telp,omitempty"`
	Foto               string  `json:"foto,omitempty"`
	Kota               string  `json:"kota,omitempty"`
	DiskonPenjualan    float64 `json:"diskon_penjualan,omitempty"`
	Sales              string  `json:"sales,omitempty"`
	KodeSales          string  `json:"kode_sales,omitempty"`
	Nonpwp             string  `json:"nonpwp,omitempty"`
	NIK                string  `json:"nik,omitempty"`
	Nofax              string  `json:"nofax,omitempty"`
	NamaToko           string  `json:"nama_toko,omitempty"`
	SaldoTabungan      float64 `json:"saldo_tabungan,omitempty"`
	PelangganKenaPajak bool    `json:"pelanggan_kena_pajak,omitempty"`
	NamaPemilik        string  `json:"nama_pemilik,omitempty"`
	CreatedAt          string  `json:"created_at"`
	CreatedBy          UserAct `json:"created_by"`
	UpdatedAt          string  `json:"updated_at"`
	UpdatedBy          UserAct `json:"updated_by"`
}

type CustomerEmbed struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}
