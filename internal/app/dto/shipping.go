package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type ShippingFilter struct {
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

type CreateUpdateShippingRequest struct {
	Code        string `json:"code" tag:"Code"`
	Name        string `json:"name" tag:"Name"`
	Description string `json:"description" tag:"Description"`
	Status      bool   `json:"status" tag:"Status"`
}

func (r CreateUpdateShippingRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r)
}

type ShippingResponse struct {
	ID          uint    `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Status      bool    `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CreatedBy   UserAct `json:"created_by"`
	UpdatedAt   string  `json:"updated_at"`
	UpdatedBy   UserAct `json:"updated_by"`
}

type ShippingEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type ShippingForTransactionData struct {
	ShippingEmbed
	ProviderMerchants []ProviderMerchantEmbed `json:"provider_merchants"`
}

type ShippingForTransactionResponse struct {
	Data []ShippingForTransactionData `json:"data"`
}
