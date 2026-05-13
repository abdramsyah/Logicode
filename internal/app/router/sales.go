package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type sales struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newSales(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *sales {
	return &sales{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *sales) initialize() {
	r := h.server.Group("/api/v1/team-sales")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Sales.Find), h.middleware.RBACMiddleware("14", "64")).Name = "Find Sales"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Sales.Find), h.middleware.RBACMiddleware("14", "64")).Name = "Find Sales"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Sales.FindByID), h.middleware.RBACMiddleware("14", "64")).Name = "Find Sales detail"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Sales.Update), h.middleware.RBACMiddleware("14", "66")).Name = "Update Sales"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Sales.Delete), h.middleware.RBACMiddleware("14", "67")).Name = "Delete Sales"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Sales.Create), h.middleware.RBACMiddleware("14", "68")).Name = "Create Sales"
}
