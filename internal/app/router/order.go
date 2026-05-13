package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type order struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newOrder(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *order {
	return &order{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *order) initialize() {
	r := h.server.Group("/api/v1/orders")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("/export-iritel", h.handlers.Order.ExportIritel, h.middleware.RBACMiddleware("7", "29")).Name = "Export order iritel"
	r.GET("/export", h.handlers.Order.Export, h.middleware.RBACMiddleware("7", "29")).Name = "Export order"
	// r.GET("/histories", middleware.HandlerWrapperJson(h.handlers.Order.FindOrderHistories), h.middleware.RBACMiddleware("7", "24")).Name = "Get order histories"
	// r.POST("/void-auth", middleware.HandlerWrapperJson(h.handlers.Order.VoidAuthorization)).Name = "Void authorization"
	// r.POST("/refund", middleware.HandlerWrapperJson(h.handlers.Order.Refund), h.middleware.RBACMiddleware("7", "36")).Name = "Refund Product"
	// r.POST("/refund", middleware.HandlerWrapperJson(h.handlers.Order.Refund), h.middleware.RBACMiddleware("7", "36")).Name = "Refund Product"

	// r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Order.FindByID), h.middleware.RBACBatchMiddleware([][]interface{}{{"7", "24"}, {"7", "29"}})).Name = "Get order detail"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Order.FindByID), h.middleware.RBACMiddleware("16", "73")).Name = "Get order detail"
	// r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Order.Find), h.middleware.RBACMiddleware("16", "74")).Name = "Get Update Order"
	// r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Order.Find), h.middleware.RBACMiddleware("16", "75")).Name = "Get Delee Order"
	
	// in use
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Order.Create), h.middleware.RBACMiddleware("16", "76")).Name = "Create order"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Order.Find), h.middleware.RBACMiddleware("16", "73")).Name = "Get order"
	
	rv2 := h.server.Group("/api/v1/reports")
	// Report Order
	rv2.GET("/orders/all", middleware.HandlerWrapperJson(h.handlers.Order.ReportOrder), h.middleware.RBACMiddleware("16", "73")).Name = "Report order"

}
