package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type Router struct {
	health             *health
	auth               *auth
	otp                *otp
	role               *role
	store              *store
	user               *user
	paymentMethod      *paymentMethod
	shipping           *shippingMethod
	permissionGroup    *permissionGroup
	product            *product
	customer           *customer
	supplier           *supplier
	sales              *sales
	qris               *qris
	order              *order
	providerMerchant   *providerMerchant
	stockOpname        *stockOpname
	pendingTransaction *pendingTransaction
	purchase           *purchase
}

func NewRouter(server *echo.Echo, handlers handler.Handlers, cmiddleware *middleware.CustomMiddleware) (router *Router) {
	return &Router{
		health:             newHealth(server, handlers, cmiddleware),
		auth:               newAuth(server, handlers, cmiddleware),
		otp:                newOTP(server, handlers, cmiddleware),
		role:               newRole(server, handlers, cmiddleware),
		store:              newStore(server, handlers, cmiddleware),
		user:               newUser(server, handlers, cmiddleware),
		paymentMethod:      newPaymentMethod(server, handlers, cmiddleware),
		shipping:           newShipping(server, handlers, cmiddleware),
		permissionGroup:    newPermissionGroup(server, handlers, cmiddleware),
		product:            newProduct(server, handlers, cmiddleware),
		customer:           newCustomer(server, handlers, cmiddleware),
		supplier:           newSupplier(server, handlers, cmiddleware),
		sales:              newSales(server, handlers, cmiddleware),
		qris:               newQris(server, handlers, cmiddleware),
		order:              newOrder(server, handlers, cmiddleware),
		providerMerchant:   newProviderMerchant(server, handlers, cmiddleware),
		stockOpname:        newStockOpname(server, handlers, cmiddleware),
		pendingTransaction: newPendingTransaction(server, handlers, cmiddleware),
		purchase:           newPurchase(server, handlers, cmiddleware),
	}
}

func (r *Router) Initialize() {
	r.health.initialize()
	r.auth.initialize()
	r.otp.initialize()
	r.role.initialize()
	r.store.initialize()
	r.user.initialize()
	r.paymentMethod.initialize()
	r.shipping.initialize()
	r.permissionGroup.initialize()
	r.product.initialize()
	r.customer.initialize()
	r.supplier.initialize()
	r.sales.initialize()
	r.qris.initialize()
	r.order.initialize()
	r.providerMerchant.initialize()
	r.stockOpname.initialize()
	r.pendingTransaction.initialize()
	r.purchase.initialize()
}
