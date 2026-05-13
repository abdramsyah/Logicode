package dto

import validation "github.com/go-ozzo/ozzo-validation/v4"

type ProviderMerchantFilter struct {
	Code   *string `query:"code"`
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

type CreateUpdateProviderMerchantRequest struct {
	Name      string `json:"name" tag:"Nama"`
	Code      string `json:"code" tag:"Kode"`
	IsDefault *bool  `json:"is_default" tag:"Default"`
	Status    string `json:"status" tag:"Status"`
	Saldo     string `json:"saldo" tag:"Saldo"`
}

func (r CreateUpdateProviderMerchantRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name,
			validation.Required,
			validation.Length(1, 50)),
		validation.Field(&r.Code,
			validation.Required,
			validation.Length(1, 10)),
		validation.Field(&r.IsDefault),
		validation.Field(&r.Status,
			validation.Required,
			validation.In("active", "inactive")),
	)
}

type ProviderMerchantResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	Code      string  `json:"code"`
	Saldo     string  `json:"saldo"`
	IsDefault *bool   `json:"is_default"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
	CreatedBy UserAct `json:"created_by"`
	UpdatedAt string  `json:"updated_at"`
	UpdatedBy UserAct `json:"updated_by"`
}

type ProviderMerchantEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
