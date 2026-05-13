package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type SalesFilter struct {
	Code   *string `query:"code"`
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

type CreateUpdateSalesRequest struct {
	Code         string `json:"code" tag:"Kode"`
	Name         string `json:"name" tag:"Name"`
	Nik          string `json:"nik" tag:"NIK"`
	NPWP         string `json:"npwp" tag:"NPWP"`
	Alamat       string `json:"alamat" tag:"Alamat"`
	Telp         string `json:"telp" tag:"Telepon"`
	Divisi       string `json:"divisi" tag:"Divisi"`
	NoRekening   string `json:"no_rekening" tag:"No Rekening"`
	StartWorking string `json:"start_working" tag:"Tanggal Mulai Kerja"`
	BankName     string `json:"bank_name" tag:"Nama Bank"`
}

func (r CreateUpdateSalesRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Code,
			validation.Required.Error("Kode is required"),
			validation.Length(1, 20).Error("Kode must be between 1 and 20 characters")),
		validation.Field(&r.Name,
			validation.Required.Error("Name is required"),
			validation.Length(1, 50).Error("Name must be between 1 and 50 characters")),
		validation.Field(&r.Nik,
			validation.Required.Error("NIK is required"),
			validation.Length(16, 16).Error("NIK must be 16 characters")),
		validation.Field(&r.NPWP,
			validation.Required.Error("NPWP is required"),
			validation.Length(15, 15).Error("NPWP must be 15 characters")),
		validation.Field(&r.Alamat,
			validation.Required.Error("Alamat is required"),
			validation.Length(1, 255).Error("Alamat must be between 1 and 255 characters")),
		validation.Field(&r.Telp,
			validation.Required.Error("Telepon is required"),
			validation.Length(10, 13).Error("Telepon must be between 10 and 13 characters")),
		validation.Field(&r.Divisi,
			validation.Required.Error("Divisi is required")),
		validation.Field(&r.NoRekening,
			validation.Required.Error("No Rekening is required"),
			validation.Length(10, 20).Error("No Rekening must be between 10 and 20 characters")),
		validation.Field(&r.StartWorking,
			validation.Required.Error("Tanggal Mulai Kerja is required")),
		// validation.Date("01-02-2006").Error("Tanggal Mulai Kerja must be in format DD-MM-YYYY")),
		validation.Field(&r.BankName,
			validation.Required.Error("Nama Bank is required")),
	)
}

type SalesResponse struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	Code         string  `json:"code"`
	Nik          string  `json:"nik"`
	NPWP         string  `json:"npwp"`
	Alamat       string  `json:"alamat"`
	Telp         string  `json:"telp"`
	Divisi       string  `json:"divisi"`
	NoRekening   string  `json:"no_rekening"`
	BankName     string  `json:"bank_name"`
	StartWorking string  `json:"start_working"`
	CreatedAt    string  `json:"created_at"`
	CreatedBy    UserAct `json:"created_by"`
	UpdatedAt    string  `json:"updated_at"`
	UpdatedBy    UserAct `json:"updated_by"`
}

type SalesEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
