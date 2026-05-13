package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type providerMerchant struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newProviderMerchant(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *providerMerchant {
	return &providerMerchant{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *providerMerchant) initialize() {
	r := h.server.Group("/api/v1/provider-merchants")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.Find), h.middleware.RBACMiddleware("8", "25")).Name = "Find provider merchant"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.FindAll), h.middleware.RBACMiddleware("8", "25")).Name = "Find all provider merchant"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.FindByID), h.middleware.RBACMiddleware("8", "25")).Name = "Find provider merchant detail"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.Update), h.middleware.RBACMiddleware("8", "26")).Name = "Update provider merchant"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.Delete), h.middleware.RBACMiddleware("8", "27")).Name = "Delete provider merchant"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.ProviderMerchant.Create), h.middleware.RBACMiddleware("8", "28")).Name = "Create provider merchant"
}
