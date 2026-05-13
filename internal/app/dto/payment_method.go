package dto

import (
	"retail-pos-be/internal/app/constant"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type PaymentMethodFilter struct {
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

type CreateUpdatePaymentMethodRequest struct {
	Code        string  `json:"code" tag:"Code"`
	Name        string  `json:"name" tag:"Name"`
	Description *string `json:"description" tag:"Description"`
	Status      string  `json:"status" tag:"Status"`
}

func (r CreateUpdatePaymentMethodRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Code,
			validation.Required),
		validation.Field(&r.Name,
			validation.Required),
		validation.Field(&r.Status,
			validation.Required, validation.In(constant.PaymentMethodStatusActive, constant.PaymentMethodStatusInactive)),
	)
}

type PaymentMethodResponse struct {
	ID          uint    `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CreatedBy   UserAct `json:"created_by"`
	UpdatedAt   string  `json:"updated_at"`
	UpdatedBy   UserAct `json:"updated_by"`
}

type PaymentMethodEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type PaymentMethodForTransactionData struct {
	PaymentMethodEmbed
	ProviderMerchants []ProviderMerchantEmbed `json:"provider_merchants"`
}

type PaymentMethodForTransactionResponse struct {
	Data []PaymentMethodForTransactionData `json:"data"`
}
