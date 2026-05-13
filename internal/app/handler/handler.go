package handler

import (
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/service"
)

// HandlerOption option for handler, including all service
type HandlerOption struct {
	commons.Options
	*service.Services
}

type Handlers struct {
	Health             HealthHandler
	Auth               AuthHandler
	OTP                OTPHandler
	Role               RoleHandler
	Store              StoreHandler
	User               UserHandler
	PaymentMethod      PaymentMethodHandler
	Shipping           ShippingHandler
	PermissionGroup    PermissionGroupHandler
	Product            ProductHandler
	PromoProduct       PromoProductHandler
	Qris               QrisHandler
	Order              OrderHandler
	ProviderMerchant   ProviderMerchantHandler
	ProductHistory     ProductHistoryHandler
	StockOpname        StockOpnameHandler
	PendingTransaction PendingTransactionHandler
	Customer           CustomerHandler
	Supplier           SupplierHandler
	Sales              SalesHandler
	Purchase           PurchaseHandler
}
