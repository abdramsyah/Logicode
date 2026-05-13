package xendit

const (
	QrisCurrency    = "IDR"
	QrisTypeDynamic = "DYNAMIC"
)

type CreateQrCodeRequest struct {
	ReferenceId string  `json:"reference_id"`
	Type        string  `json:"type"`
	Currency    string  `json:"currency"`
	Amount      float64 `json:"amount"`
	ExpiresAt   string  `json:"expires_at"`
	//ExternalId  string  `json:"external_id"`
	//CallbackUrl string  `json:"callback_url"`
}

type CreateQrCodeResponse struct {
	ReferenceId string  `json:"reference_id"`
	Type        string  `json:"type"`
	Currency    string  `json:"currency"`
	Amount      float64 `json:"amount"`
	ChannelCode string  `json:"channel_code"`
	ExpiresAt   string  `json:"expires_at"`
	Metadata    string  `json:"metadata"`
	BusinessId  string  `json:"business_id"`
	ID          string  `json:"id"`
	Created     string  `json:"created"`
	Updated     string  `json:"updated"`
	QrString    string  `json:"qr_string"`
	Status      string  `json:"status"`
}

type (
	XenditApiError struct {
		ErrorCode string        `json:"error_code"`
		Message   string        `json:"message"`
		Errors    []XenditError `json:"errors"`
	}
	XenditError struct {
		Path    string `json:"path"`
		Message string `json:"message"`
	}
)
