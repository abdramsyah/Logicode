package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type shippingMethod struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newShipping(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *shippingMethod {
	return &shippingMethod{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *shippingMethod) initialize() {
	r := h.server.Group("/api/v1/shipping")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Shipping.Update), h.middleware.RBACMiddleware("4", "15")).Name = "Update shipping"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Shipping.Delete), h.middleware.RBACMiddleware("4", "16")).Name = "Delete shipping"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Shipping.Create), h.middleware.RBACMiddleware("4", "17")).Name = "Create shipping"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Shipping.FindByID), h.middleware.RBACMiddleware("4", "14")).Name = "Find shipping detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Shipping.Find), h.middleware.RBACMiddleware("4", "14")).Name = "Find shipping"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Shipping.FindAll), h.middleware.RBACMiddleware("4", "14")).Name = "Find shipping"
}
