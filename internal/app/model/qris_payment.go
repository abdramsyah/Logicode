package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type (
	QrisPayment struct {
		ID                 string
		QrisType           string
		QrisProvider       string
		ChannelCode        string
		BusinessId         string
		ExternalId         string
		ReferenceId        string
		Amount             decimal.Decimal
		QrString           string
		QrisStatus         string
		Metadata           string
		ExpiresAt          string
		ProviderCreated    string
		ProviderUpdated    string
		CreatedAt          time.Time
		UpdatedAt          time.Time
		CallbackQrisStatus string
		CallbackQrString   string
		CallbackQrId       string
		CallbackBusinessId string
		ReceiptId          string
		PaymentSource      string
		Mid                string
		Nmid               string
		MerchantName       string
		LocalExpiresAt     time.Time
	}
)
