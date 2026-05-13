package dto

import (
	"retail-pos-be/internal/app/constant"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

const (
	APP_ENV_PROD                 string = "PROD"
	MID_DEFAULT                  string = "632327673_DEV"
	NMID_DEFAULT                 string = "ID2024320571753_DEV"
	MERCHANT_NAME_DEFAULT        string = "Suri Retail Nusantara DEV"
	QR_CALLBACK_STATUS_SUCCEEDED string = "SUCCEEDED"
	QRIS_TYPE_STATIC             string = "STATIC"
	QRIS_TYPE_DYNAMIC            string = "DYNAMIC"
	QR_STRING_DEMO               string = "00020101021226570011ID.DANA.WWW011893600915063232767302096323276730303UKE51440014ID.CO.QRIS.WWW0215ID20243205717530303UKE5204899953033605405100005802ID5921Suri Retail Nusantara6015Kota Jakarta Se61051287062720115KgMXvT6fMWZyMph60490011ID.DANA.WWW0425MER20210714007745096086410501163049610"
)

type GenerateQrisRequest struct {
	ProviderMerchantID uint            `json:"provider_merchant_id" tag:"ID Provider Merchant"`
	InstrumentCode     int             `json:"instrument_code" tag:"Kode Instrument"`
	Amount             decimal.Decimal `json:"amount" tag:"Nominal"`
	ReferenceNo        string          `json:"reference_no" tag:"reference_no"`
	QrisType           string          `json:"qris_type" tag:"qris_type"`
}

type GenerateQrisResponse struct {
	QrisType           string
	RawData            string
	Base64Encoding     string
	MerchantId         string
	MerchantName       string
	NationalMerchantId string
	QrisPaymentId      string
	ExpiresAt          string
	QrSessionInMinute  int
}

func (r GenerateQrisRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.ProviderMerchantID,
			validation.Required),
		validation.Field(&r.InstrumentCode,
			validation.In(constant.InstrumentCodeUnspecified, constant.InstrumentCodeDebitCard, constant.InstrumentCodeCreditCard, constant.InstrumentCodeEmoney)),
		validation.Field(&r.Amount,
			validation.Required),
	)
}

type QrisResponse struct {
	QrisType           string `json:"qris_type"`
	Base64Image        string `json:"base64_image"`
	RawData            string `json:"raw_data"`
	MerchantId         string `json:"mid"`
	MerchantName       string `json:"merchant_name"`
	NationalMerchantId string `json:"nmid"`
	QrId               string `json:"qr_id"`
	ExpiresAt          string `json:"expires_at"`
	QrSessionInMinute  int    `json:"qr_session_in_minute"`
}

type CheckQrCodeStatus struct {
	QrId               string `json:"qr_id"`
	ReferenceId        string `json:"reference_id"`
	ExternalId         string `json:"external_id"`
	ChannelCode        string `json:"channel_code"`
	ProviderCreated    string `json:"provider_created"`
	ProviderUpdated    string `json:"provider_updated"`
	CallbackQrisStatus string `json:"callback_qris_status"`
	CallbackQrString   string `json:"callback_qr_string"`
	ReceiptId          string `json:"receipt_id"`
	PaymentSource      string `json:"payment_source"`
	Mid                string `json:"mid"`
	MerchantName       string `json:"merchant_name"`
	Nmid               string `json:"nmid"`
	ExpiresAt          string `json:"expires_at"`
}

type (
	QrCodePaymentCallback struct {
		Event       string      `json:"event"`
		Created     string      `json:"created"`
		BusinessId  string      `json:"business_id"`
		PaymentData PaymentData `json:"data"`
	}
	PaymentData struct {
		ID               string          `json:"id"`
		BusinessId       string          `json:"business_id"`
		Currency         string          `json:"currency"`
		Amount           decimal.Decimal `json:"amount"`
		CallbackQrStatus string          `json:"status"`
		Created          string          `json:"created"`
		QrId             string          `json:"qr_id"`
		CallbackQrString string          `json:"qr_string"`
		ReferenceId      string          `json:"reference_id"`
		QrType           string          `json:"type"`
		ChannelCode      string          `json:"channel_code"`
		ExpiresAt        string          `json:"expires_at"`
		QrCodeMetadata   `json:"metadata"`
		PaymentDetail    `json:"payment_detail"`
	}
	QrCodeMetadata struct {
		BranchCode string `json:"branch_code"`
	}
	PaymentDetail struct {
		ReceiptId     string `json:"receipt_id"`
		PaymentSource string `json:"source"`
	}
)
