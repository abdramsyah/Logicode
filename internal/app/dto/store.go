package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type StoreFilter struct {
	Name *string `query:"name"`
}

type CreateUpdateStoreRequest struct {
	Name        string `json:"name" tag:"Name"`
	StoreCode   string `json:"store_code" tag:"Store Code"`
	Address     string `json:"address" tag:"Address"`
	City        string `json:"city" tag:"City"`
	Province    string `json:"province" tag:"Province"`
	ZipCode     string `json:"zip_code" tag:"Zip Code"`
	PhoneNumber string `json:"phone_number" tag:"Phone Number"`
	WaNumber    string `json:"wa_number" tag:"Whatsapp Number"`
	Status      string `json:"status" tag:"Status"`
}

func (r CreateUpdateStoreRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name,
			validation.Required),
		validation.Field(&r.StoreCode,
			validation.Required,
			validation.Length(3, 3), is.Digit),
		validation.Field(&r.Address,
			validation.Required),
		validation.Field(&r.City,
			validation.Required),
		validation.Field(&r.Province,
			validation.Required),
		validation.Field(&r.PhoneNumber,
			validation.Required, validation.Length(8, 10), is.Digit),
		validation.Field(&r.WaNumber,
			validation.Required, validation.Length(10, 13), is.Digit),
		validation.Field(&r.Status,
			validation.Required),
	)
}

type StoreResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	StoreCode   string  `json:"store_code"`
	Address     string  `json:"address"`
	CreatedAt   string  `json:"created_at"`
	CreatedBy   UserAct `json:"created_by"`
	UpdatedAt   string  `json:"updated_at"`
	UpdatedBy   UserAct `json:"updated_by"`
	City        string  `json:"city"`
	Province    string  `json:"province"`
	ZipCode     string  `json:"zip_code"`
	PhoneNumber string  `json:"phone_number"`
	WaNumber    string  `json:"wa_number"`
	Status      string  `json:"status"`
}

type StoreEmbed struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	StoreCode   string `json:"store_code"`
	Address     string `json:"address"`
	City        string `json:"city"`
	Province    string `json:"province"`
	ZipCode     string `json:"zip_code"`
	PhoneNumber string `json:"phone_number"`
	WaNumber    string `json:"wa_number"`
}
