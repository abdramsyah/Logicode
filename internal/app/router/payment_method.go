package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type paymentMethod struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newPaymentMethod(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *paymentMethod {
	return &paymentMethod{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *paymentMethod) initialize() {
	r := h.server.Group("/api/v1/payment-methods")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.Update), h.middleware.RBACMiddleware("4", "15")).Name = "Update payment method"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.Delete), h.middleware.RBACMiddleware("4", "16")).Name = "Delete payment method"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.Create), h.middleware.RBACMiddleware("4", "17")).Name = "Create payment method"
	r.GET("/transaction", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.FindForTransaction)).Name = "Find payment method"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.FindByID), h.middleware.RBACMiddleware("4", "14")).Name = "Find payment method detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.PaymentMethod.Find), h.middleware.RBACMiddleware("4", "14")).Name = "Find payment method"
}
