package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type customer struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newCustomer(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *customer {
	return &customer{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *customer) initialize() {
	r := h.server.Group("/api/v1/customer")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Customer.Update), h.middleware.RBACMiddleware("12", "51")).Name = "Update Customer"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Customer.Delete), h.middleware.RBACMiddleware("12", "52")).Name = "Delete Customer"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Customer.Create), h.middleware.RBACMiddleware("12", "53")).Name = "Create Customer"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Customer.FindByID), h.middleware.RBACMiddleware("12", "50")).Name = "Find Customer Detail"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Customer.FindAll), h.middleware.RBACMiddleware("12", "50")).Name = "Find All Customers"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Customer.Find), h.middleware.RBACMiddleware("12", "50")).Name = "Find Customers"
}
