package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
	"retail-pos-be/internal/app/constant"
)

type PendingTransactionRequest struct {
	Products            []OrderProductRequest `json:"products"`
	Total               decimal.Decimal       `json:"total"`
	TotalDiscount       decimal.Decimal       `json:"total_discount"`
	NetValue            decimal.Decimal       `json:"net_value"`
	TotalReceived       decimal.Decimal       `json:"total_received"`
	BalancePaid         decimal.Decimal       `json:"balance_paid"`
	PaymentMethodID     uint                  `json:"payment_method_id"`
	ProviderMerchantID  uint                  `json:"provider_merchant_id"`
	BankRefNo           string                `json:"bank_ref_no"`
	QrisRaw             string                `json:"qris_raw"`
	BankCardNo          string                `json:"bank_card_no"`
	QrID                string                `json:"qr_id"`
	CustomerPhoneNumber string                `json:"customer_phone_number"`
}

func (r PendingTransactionRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Products,
			validation.Required),
		validation.Field(&r.Total,
			validation.Required),
		validation.Field(&r.NetValue,
			validation.Required),
		validation.Field(&r.TotalReceived,
			validation.Required),
		validation.Field(&r.PaymentMethodID,
			validation.Required),
		validation.Field(&r.CustomerPhoneNumber,
			validation.Required),
	)
}

type CreatePendingTransactionResponse struct {
	ID uint `json:"id"`
}

type PendingTransactionHistoryFilter struct {
	StoreID             *uint   `query:"store_id"`
	CustomerPhoneNumber *string `query:"customer_phone_number"`
	Status              *string `query:"status"`
	CallbackStatus      *string `query:"callback_status"`
}

type PendingTransactionFilter struct {
	StoreID              *uint   `query:"store_id"`
	UserID               *uint   `query:"user_id"`
	TransactionDateStart *string `query:"transaction_date_start"`
	TransactionDateEnd   *string `query:"transaction_date_end"`
	Status               *string `query:"status"`
	CallbackStatus       *string `query:"callback_status"`
}

type PendingTransactionHistory struct {
	ID                  uint   `json:"id"`
	CustomerPhoneNumber string `json:"customer_phone_number"`
	CreatedAt           string `json:"created_at"`
	Total               string `json:"total"`
	ProductCount        uint   `json:"product_count"`
}

type PendingTransactionHistoriesResponse struct {
	Date string                      `json:"date"`
	Data []PendingTransactionHistory `json:"data"`
}

type PendingTransactionDetailResponse struct {
	ID                  uint                   `json:"id"`
	Total               string                 `json:"total"`
	TotalDiscount       string                 `json:"total_discount"`
	NetValue            string                 `json:"net_value"`
	TotalReceived       string                 `json:"total_received"`
	BalancePaid         string                 `json:"balance_paid"`
	BankRefno           string                 `json:"bank_refno"`
	BankCardNo          string                 `json:"bank_card_no"`
	QrID                string                 `json:"qr_id"`
	CustomerPhoneNumber string                 `json:"customer_phone_number"`
	CreatedAt           string                 `json:"created_at"`
	CreatedBy           UserOrder              `json:"created_by"`
	PaymentMethod       PaymentMethodEmbed     `json:"payment_method"`
	Store               StoreEmbed             `json:"store"`
	ProviderMerchant    *ProviderMerchantEmbed `json:"bank"`
	Products            []OrderProductResponse `json:"products"`
}

type PendingTransactionResponse struct {
	ID                  uint               `json:"id"`
	CustomerPhoneNumber string             `json:"customer_phone_number"`
	CreatedAt           string             `json:"created_at"`
	CreatedBy           UserAct            `json:"created_by"`
	PaymentMethod       PaymentMethodEmbed `json:"payment_method"`
	Store               StoreEmbed         `json:"store"`
	ProductCount        uint               `json:"product_count"`
}

type UpdateStatusPendingTransactionRequest struct {
	Status string `json:"status"`
}

func (r UpdateStatusPendingTransactionRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Status,
			validation.Required, validation.In(constant.PendingTransactionStatusPending, constant.PendingTransactionStatusSuccess, constant.PendingTransactionStatusCanceled)),
	)
}
