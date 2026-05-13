package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type supplier struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newSupplier(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *supplier {
	return &supplier{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *supplier) initialize() {
	r := h.server.Group("/api/v1/supplier")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Supplier.FindByID), h.middleware.RBACMiddleware("13", "60")).Name = "Find Supplier Detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Supplier.Find), h.middleware.RBACMiddleware("13", "60")).Name = "Find Supplier"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Supplier.FindAll), h.middleware.RBACMiddleware("13", "60")).Name = "Find All Supplier"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Supplier.Update), h.middleware.RBACMiddleware("13", "61")).Name = "Updated Supplier"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Supplier.Delete), h.middleware.RBACMiddleware("13", "62")).Name = "Delete Supplier"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Supplier.Create), h.middleware.RBACMiddleware("13", "63")).Name = "Create Supplier"
}
