package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type PurchaseFilter struct {
	Name   *string `query:"name"`
	Status *string `query:"status"`
}

type CreateUpdatePurchaseRequest struct {
	Supplier          string                    `json:"supplier" tag:"Supplier"`
	SupplierCode      string                    `json:"supplier_code" tag:"Supplier Code"`
	KodeKas           int                       `json:"kode_kas" tag:"KodeKas"`
	Keterangan        *string                   `json:"keterangan,omitempty" tag:"Keterangan"`
	Diskon            decimal.Decimal           `json:"diskon" tag:"Diskon"`
	Tax               decimal.Decimal           `json:"tax" tag:"Tax"`
	Quantity          decimal.Decimal           `json:"quantity" tag:"Quantity"`
	Lunas             *bool                     `json:"lunas" tag:"Lunas"`
	Hutang            decimal.Decimal           `json:"hutang" tag:"Hutang"`
	Po                *bool                     `json:"po" tag:"PO"`
	JasaKirim         *int                      `json:"jasa_kirim,omitempty" tag:"JasaKirim"`
	BiayaKirim        decimal.Decimal           `json:"biaya_kirim" tag:"BiayaKirim"`
	KekuranganDeposit decimal.Decimal           `json:"kekurangan_deposit" tag:"KekuranganDeposit"`
	PenggunaanDeposit decimal.Decimal           `json:"penggunaan_deposit" tag:"PenggunaanDeposit"`
	KekuranganBay     *bool                     `json:"kekurangan_sdh_dibayar" tag:"KekuranganBayar"`
	Products          []PurchaseProductsRequest `json:"products"`
	// GrandTotal        decimal.Decimal           `json:"grand_total"`
}

func (r CreateUpdatePurchaseRequest) Validate() error {
	validation.ErrorTag = "tag"
	return validation.ValidateStruct(&r,
		validation.Field(&r.Supplier,
			validation.Required, validation.Length(1, 15)),
		validation.Field(&r.SupplierCode,
			validation.Required.Error("Supplier Code is required")),
		validation.Field(&r.KodeKas,
			validation.Required, validation.Length(1, 15)),
		validation.Field(&r.Diskon,
			validation.Min(0.0)),
		validation.Field(&r.Tax,
			validation.Min(0.0)),
		validation.Field(&r.Quantity,
			validation.Required, validation.Min(0.0)),
		validation.Field(&r.Lunas,
			validation.NilOrNotEmpty),
		validation.Field(&r.Po,
			validation.NilOrNotEmpty),
		validation.Field(&r.BiayaKirim,
			validation.Min(0.0)),
		validation.Field(&r.KekuranganDeposit,
			validation.Min(0.0)),
		validation.Field(&r.PenggunaanDeposit,
			validation.Min(0.0)),
		validation.Field(&r.KekuranganBay,
			validation.NilOrNotEmpty),
		// validation.Field(&r.GrandTotal,
		// 	validation.Required, validation.Min(0.0)),
	)
}

type PurchaseResponse struct {
	ID                   uint                      `json:"id"`
	Code                 string                    `json:"code" tag:"Code"`
	Supplier             SupplierResponse          `json:"supplier" tag:"Supplier"`
	KodeKas              string                    `json:"kode_kas" tag:"KodeKas"`
	ProviderMerchant     ProviderMerchantEmbed     `json:"provider_merchant" tag:"ProviderMerchant"`
	Keterangan           *string                   `json:"keterangan,omitempty" tag:"Keterangan"`
	Diskon               decimal.Decimal           `json:"diskon" tag:"Diskon"`
	Tax                  decimal.Decimal           `json:"tax" tag:"Tax"`
	Quantity             decimal.Decimal           `json:"quantity" tag:"Quantity"`
	Lunas                *bool                     `json:"lunas" tag:"Lunas"`
	Hutang               decimal.Decimal           `json:"hutang" tag:"Hutang"`
	Po                   *bool                     `json:"po" tag:"PO"`
	JasaKirim            string                    `json:"jasa_kirim,omitempty" tag:"JasaKirim"`
	Shipping             ShippingEmbed             `json:"shipping,omitempty" tag:"Shipping"`
	BiayaKirim           decimal.Decimal           `json:"biaya_kirim" tag:"BiayaKirim"`
	LokasiStok           string                    `json:"lokasi_stok" tag:"LokasiStok"`
	KekuranganDeposit    decimal.Decimal           `json:"kekurangan_deposit" tag:"KekuranganDeposit"`
	PenggunaanDeposit    decimal.Decimal           `json:"penggunaan_deposit" tag:"PenggunaanDeposit"`
	KekuranganSdhDibayar *bool                     `json:"kekurangan_sdh_dibayar" tag:"KekuranganBayar"`
	GrandTotal           decimal.Decimal           `json:"grand_total" tag:"GrandTotal"`
	Products             []ProductPurchaseResponse `json:"products"` // Menggunakan slice ProductResponse
	CreatedAt            string                    `json:"created_at"`
	CreatedBy            UserAct                   `json:"created_by"`
	UpdatedAt            string                    `json:"updated_at,omitempty"` // Field opsional, bisa kosong
	UpdatedBy            UserAct                   `json:"updated_by,omitempty"` // Field opsional, bisa kosong
}

type PurchaseEmbed struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type PurchaseForTransactionData struct {
	PurchaseEmbed
	ProviderMerchants []ProviderMerchantEmbed `json:"provider_merchants"`
}

type PurchaseForTransactionResponse struct {
	Data []PurchaseForTransactionData `json:"data"`
}

type ProductPurchaseResponse struct {
	ID                 uint            `json:"id"`
	ItemCode           string          `json:"item_code"`
	ProductName        string          `json:"product_name"`
	CategoryProduct    string          `json:"category_product"`
	Stock              int             `json:"stock"`
	PurchasePrice      string          `json:"purchase_price"`
	SellingPriceCarton decimal.Decimal `json:"selling_price_carton"`
	SellingPricePack   decimal.Decimal `json:"selling_price_pack"`
	SellingPricePcs    decimal.Decimal `json:"selling_price_pcs"`
	Expired            string          `json:"expired"`
	CartonToPack       int             `json:"carton_to_pack"`
	PackToQuantity     int             `json:"pack_to_quantity"`
	CreatedAt          string          `json:"created_at"`
	CreatedBy          UserAct         `json:"created_by"`
	UpdatedAt          string          `json:"updated_at"`
	UpdatedBy          UserAct         `json:"updated_by"`
	TotalCarton        int             `json:"total_carton"`
	TotalPack          int             `json:"total_pack"`
	TotalQuantity      int             `json:"total_quantity"`

	QuantityInCarton int             `json:"quantity_in_carton"`
	QuantityInPack   int             `json:"quantity_in_pack"`
	QuantityInPcs    int             `json:"quantity_in_pcs"`
	Price            decimal.Decimal `json:"price"`
}
