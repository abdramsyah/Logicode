package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type purchase struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newPurchase(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *purchase {
	return &purchase{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *purchase) initialize() {
	r := h.server.Group("/api/v1/purchase")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Purchase.Find), h.middleware.RBACMiddleware("15", "69")).Name = "Find purchase"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Purchase.FindAll), h.middleware.RBACMiddleware("15", "69")).Name = "Find purchase"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Purchase.FindByID), h.middleware.RBACMiddleware("15", "69")).Name = "Find purchase detail"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Purchase.Update), h.middleware.RBACMiddleware("15", "71")).Name = "Update purchase"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Purchase.Delete), h.middleware.RBACMiddleware("15", "72")).Name = "Delete purchase"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Purchase.Create), h.middleware.RBACMiddleware("15", "73")).Name = "Create purchase"
}
