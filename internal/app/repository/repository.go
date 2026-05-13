package repository

import (
	"retail-pos-be/internal/app/commons"
)

// Option anything any repo object needed
type Option struct {
	commons.Options
}

// Repository all repo object injected here
type Repository struct {
	User               IUserRepository
	PermissionGroup    IPermissionGroupRepository
	Permission         IPermissionRepository
	AuditTrail         IAuditTrailRepository
	Role               IRoleRepository
	Store              IStoreRepository
	ForgotPassword     IForgotPasswordRepository
	OTP                IOTPRepository
	PaymentMethod      IPaymentMethodRepository
	Shipping           IShippingRepository
	Product            IProductRepository
	PromoProduct       IPromoProductRepository
	ProviderMerchant   IProviderMerchantRepository
	Order              IOrderRepository
	ProductHistory     IProductHistoryRepository
	StockOpname        IStockOpnameRepository
	QrisPayment        IQrisPaymentRepository
	PendingTransaction IPendingTransactionRepository
	Customer           ICustomerRepository
	Supplier           ISupplierRepository
	Sales              ISalesRepository
	Purchase           IPurchaseRepository
}
