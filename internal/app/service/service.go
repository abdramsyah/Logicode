package service

import (
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/pkg/email"
	"retail-pos-be/internal/app/pkg/pg/xendit"
	"retail-pos-be/internal/app/repository"
	"retail-pos-be/pkg/cache"
)

// Option anything any service object needed
type Option struct {
	commons.Options
	*repository.Repository
	Cache         cache.ICache
	EMailService  email.IEmailService
	XenditService xendit.IXenditService
}

// Services all service object injected here
type Services struct {
	Health             IHealthService
	Auth               IAuthService
	OTP                IOTPService
	AuditTrail         IAuditTrailService
	User               IUserService
	Role               IRoleService
	Store              IStoreService
	PaymentMethod      IPaymentMethodService
	Shipping           IShippingService
	PermissionGroup    IPermissionGroupService
	Permission         IPermissionService
	Product            IProductService
	PromoProduct       IPromoProductService
	Qris               IQrisService
	Order              IOrderService
	ProviderMerchant   IProviderMerchantService
	ProductHistory     IProductHistoryService
	StockOpname        IStockOpnameService
	PendingTransaction IPendingTransactionService
	Customer           ICustomerService
	Supplier           ISupplierService
	Sales              ISalesService
	Purchase           IPurchaseService
}
