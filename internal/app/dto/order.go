package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type OrderRequest struct {
	// OrderCode       string          `json:"order_code"`        // Kode unik order
	CustomerID      int64           `json:"customer_id"` // ID pelanggan
	OrderDate       string          `json:"order_date"`  // Tanggal order (format: ISO 8601)
	KodeKas         int             `json:"kode_kas" tag:"KodeKas"`
	Status          string          `json:"status"`            // Status pesanan
	PaymentMethodID string          `json:"payment_method_id"` // Metode pembayaran
	TotalAmount     decimal.Decimal `json:"total_amount"`      // Total sebelum diskon, pajak, dll.
	Discount        decimal.Decimal `json:"discount"`          // Diskon pada pesanan
	Tax             decimal.Decimal `json:"tax"`               // Pajak pada pesanan
	ShippingFee     decimal.Decimal `json:"shipping_fee"`      // Biaya pengiriman
	ShippingAddress string          `json:"shipping_address"`  // Alamat pengiriman
	Notes           string          `json:"notes"`             // Catatan tambahan
	GrandTotal      decimal.Decimal `json:"grand_total"`       // Total akhir
	// Products        []PurchaseProductsRequest `json:"products"`
}

func (r OrderRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		// validation.Field(&r.OrderCode, validation.Required, validation.Length(1, 25)),
		validation.Field(&r.CustomerID, validation.Required),
		// validation.Field(&r.OrderDate, validation.Required, validation.Date("2006-01-02T15:04:05Z")),
		// validation.Field(&r.Status, validation.Required, validation.In("pending", "paid", "shipped", "canceled")),
		// validation.Field(&r.PaymentMethod, validation.Required, validation.In("cash", "credit_card", "transfer", "e-wallet")),
		validation.Field(&r.TotalAmount, validation.Required, validation.Min(0.0)),
		validation.Field(&r.Discount, validation.Min(0.0)),
		validation.Field(&r.Tax, validation.Min(0.0)),
		validation.Field(&r.ShippingFee, validation.Min(0.0)),
		validation.Field(&r.GrandTotal, validation.Required, validation.Min(0.0)),
		validation.Field(&r.ShippingAddress, validation.Required, validation.Length(1, 255)),
		validation.Field(&r.Notes, validation.Length(0, 500)),
	)
}

type OrderHistory struct {
	ID              uint   `json:"id"`
	OrderNo         string `json:"order_no"`
	CreatedAt       string `json:"created_at"`
	Total           string `json:"total"`
	ProductCount    uint   `json:"product_count"`
	TransactionType string `json:"transaction_type"`
	HasRefund       bool   `json:"has_refund"`
}

type OrderHistoriesResponse struct {
	Date string         `json:"date"`
	Data []OrderHistory `json:"data"`
}

type OrderReference struct {
	ID        uint   `json:"id"`
	OrderNo   string `json:"order_no"`
	CreatedAt string `json:"created_at"`
}

type RefundInfo struct {
	CustomerName        string
	CustomerPhoneNumber string
	CustomerAddress     string
	Note                string
}

type OrderDetailResponse struct {
	ID                   uint                   `json:"id"`
	OrderNo              string                 `json:"order_no"`
	Total                string                 `json:"total"`
	TotalDiscount        string                 `json:"total_discount"`
	NetValue             string                 `json:"net_value"`
	TotalReceived        string                 `json:"total_received"`
	BalancePaid          string                 `json:"balance_paid"`
	InclusiveBillAmount  string                 `json:"inclusive_bill_amount"`
	InclusiveTotalTax    string                 `json:"inclusive_total_tax"`
	NonTaxableBillAmount string                 `json:"non_taxable_bill_amount"`
	BankRefno            string                 `json:"bank_refno"`
	BankCardNo           string                 `json:"bank_card_no"`
	QrID                 string                 `json:"qr_id"`
	CustomerPhoneNumber  string                 `json:"customer_phone_number"`
	CreatedAt            string                 `json:"created_at"`
	CreatedBy            UserOrder              `json:"created_by"`
	PaymentMethod        PaymentMethodEmbed     `json:"payment_method"`
	Store                StoreEmbed             `json:"store"`
	ProviderMerchant     *ProviderMerchantEmbed `json:"bank"`
	Products             []OrderProductResponse `json:"products"`
	TransactionType      string                 `json:"transaction_type"`
	HasRefund            bool                   `json:"has_refund"`
	Reference            *OrderReference        `json:"reference,omitempty"`
	RefundInfo           *RefundInfo            `json:"refund_info,omitempty"`
	RefundProducts       []OrderProductResponse `json:"refund_products"`
}

type OrderFilter struct {
	StoreID              *uint   `query:"store_id"`
	UserID               *uint   `query:"user_id"`
	TransactionDateStart *string `query:"transaction_date_start"`
	TransactionDateEnd   *string `query:"transaction_date_end"`
	UnExported           *bool   `query:"unexported"`
	OrderNo              *string `query:"order_no"`
	TransactionType      *string `query:"transaction_type"`
	EligibleToRefund     *bool   `query:"eligible_to_refund"`
}

type OrderResponse struct {
	ID            uint               `json:"id"`
	Code          string             `json:"order_no"` // Kode unik order
	Customer      CustomerEmbed      `json:"customer"`
	OrderDate     string             `json:"order_date"` // Tanggal order (format: ISO 8601)
	Status        string             `json:"status"`     // Status pesanan
	KodeKas       string             `json:"kode_kas" tag:"KodeKas"`
	PaymentMethod PaymentMethodEmbed `json:"payment_method" tag:"PaymentMethod"`
	// ProviderMerchant     ProviderMerchantEmbed     `json:"provider_merchant" tag:"ProviderMerchant"`
	Notes                string                    `json:"notes" tag:"Notes"`
	Discount             float64                   `json:"discount" tag:"Discount"`
	Tax                  decimal.Decimal           `json:"tax" tag:"Tax"`
	Quantity             decimal.Decimal           `json:"quantity" tag:"Quantity"`
	Lunas                *bool                     `json:"lunas" tag:"Lunas"`
	Hutang               decimal.Decimal           `json:"hutang" tag:"Hutang"`
	Po                   *bool                     `json:"po" tag:"PO"`
	JasaKirim            string                    `json:"jasa_kirim,omitempty" tag:"JasaKirim"`
	Shipping             ShippingEmbed             `json:"shipping,omitempty" tag:"Shipping"`
	ShippingFee          decimal.Decimal           `json:"shipping_fee" tag:"BiayaKirim"`
	LokasiStok           string                    `json:"lokasi_stok" tag:"LokasiStok"`
	KekuranganDeposit    decimal.Decimal           `json:"kekurangan_deposit" tag:"KekuranganDeposit"`
	PenggunaanDeposit    decimal.Decimal           `json:"penggunaan_deposit" tag:"PenggunaanDeposit"`
	KekuranganSdhDibayar *bool                     `json:"kekurangan_sdh_dibayar" tag:"KekuranganBayar"`
	StatusPayment        string                    `json:"status_payment" tag:"StatusPayment"`
	GrandTotal           decimal.Decimal           `json:"grand_total" tag:"GrandTotal"`
	Products             []ProductPurchaseResponse `json:"products"` // Menggunakan slice ProductResponse
	CreatedAt            string                    `json:"created_at"`
	CreatedBy            UserAct                   `json:"created_by"`
	UpdatedAt            string                    `json:"updated_at,omitempty"` // Field opsional, bisa kosong
	UpdatedBy            UserAct                   `json:"updated_by,omitempty"` // Field opsional, bisa kosong
}

// type OrderResponse struct {
// 	ID                 uint               `json:"id"`
// 	OrderNo            string             `json:"order_no"`
// 	CreatedAt          string             `json:"created_at"`
// 	CreatedBy          UserAct            `json:"created_by"`
// 	PaymentMethod      PaymentMethodEmbed `json:"payment_method"`
// 	Store              StoreEmbed         `json:"store"`
// 	ProductCount       uint               `json:"product_count"`
// 	IsExported         bool               `json:"is_exported"`
// 	TransactionType    string             `json:"transaction_type"`
// 	HasRefund          bool               `json:"has_refund"`
// 	RefundProductCount uint               `json:"refund_product_count"`
// 	BalancePaid        string             `json:"balance_paid"`
// }

type CreateOrderResponse struct {
	ID uint `json:"id"`
}

type OrderHistoryFilter struct {
	OrderNo              *string `query:"order_no"`
	TransactionDateStart *string `query:"transaction_date_start"`
	TransactionDateEnd   *string `query:"transaction_date_end"`
	TransactionType      *string `query:"transaction_type"`
}

type RefundProduct struct {
	ProductID uint            `json:"product_id"`
	Qty       decimal.Decimal `json:"qty"`
}

type RefundRequest struct {
	RefundOrderID       uint                  `json:"refund_order_id"`
	RefundAmount        decimal.Decimal       `json:"refund_amount"`
	RefundProducts      []RefundProduct       `json:"refund_products"`
	Products            []OrderProductRequest `json:"products"`
	Total               decimal.Decimal       `json:"total"`
	TotalDiscount       decimal.Decimal       `json:"total_discount"`
	NetValue            decimal.Decimal       `json:"net_value"`
	TotalReceived       decimal.Decimal       `json:"total_received"`
	BalancePaid         decimal.Decimal       `json:"balance_paid"`
	CustomerName        string                `json:"customer_name"`
	CustomerPhoneNumber string                `json:"customer_phone_number"`
	CustomerAddress     string                `json:"customer_address"`
	Note                string                `json:"note"`
}

func (r RefundRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.RefundOrderID,
			validation.Required),
		validation.Field(&r.RefundAmount,
			validation.Required),
		validation.Field(&r.RefundProducts,
			validation.Required),
		validation.Field(&r.Products,
			validation.Required),
		validation.Field(&r.Total,
			validation.Required),
		validation.Field(&r.NetValue,
			validation.Required),
		validation.Field(&r.TotalReceived,
			validation.Required),
		validation.Field(&r.Note,
			validation.Required),
	)
}
