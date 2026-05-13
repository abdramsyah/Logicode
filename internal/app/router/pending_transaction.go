package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type pendingTransaction struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newPendingTransaction(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *pendingTransaction {
	return &pendingTransaction{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *pendingTransaction) initialize() {
	r := h.server.Group("/api/v1/pending-transactions")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.POST("", middleware.HandlerWrapperJson(h.handlers.PendingTransaction.Create), h.middleware.RBACMiddleware("10", "34")).Name = "Create pending transaction"
	r.GET("/histories", middleware.HandlerWrapperJson(h.handlers.PendingTransaction.FindPendingTransactionHistories), h.middleware.RBACMiddleware("10", "32")).Name = "Get pending transaction histories"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.PendingTransaction.FindByID), h.middleware.RBACMiddleware("10", "32")).Name = "Get pending transaction detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.PendingTransaction.Find), h.middleware.RBACMiddleware("10", "32")).Name = "Get pending transaction detail"
	r.PUT("/:ID/status", middleware.HandlerWrapperJson(h.handlers.PendingTransaction.UpdateStatus), h.middleware.RBACMiddleware("10", "33")).Name = "Update pending transaction status"
}
