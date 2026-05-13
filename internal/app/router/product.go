package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type product struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newProduct(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *product {
	return &product{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *product) initialize() {
	r := h.server.Group("/api/v1/products")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.POST("/upload", middleware.HandlerWrapperJson(h.handlers.Product.Upload), h.middleware.RBACMiddleware("5", "18"), middleware.BodyLimit("25MB")).Name = "Upload Product"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Product.Create), h.middleware.RBACMiddleware("5", "18")).Name = "Create Product"
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Product.FindAll), h.middleware.RBACMiddleware("5", "19")).Name = "Find All Products"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Product.Find), h.middleware.RBACMiddleware("5", "19")).Name = "Find All Products Pagination"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Product.Update), h.middleware.RBACMiddleware("5", "77")).Name = "Update Products"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Product.FindByID), h.middleware.RBACMiddleware("5", "19")).Name = "Find Products By ID"

	// rPromo := h.server.Group("/api/v1/products/promo")
	// rPromo.Use(h.middleware.JWTMiddleware)
	// rPromo.Use(h.middleware.AuditTrailMiddleware)
	// rPromo.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.PromoProduct.FindByID), h.middleware.RBACMiddleware("6", "20")).Name = "Find Promo Product By ID"
	// rPromo.GET("", middleware.HandlerWrapperJson(h.handlers.PromoProduct.Find), h.middleware.RBACMiddleware("6", "20")).Name = "Find Promo Products"
	// rPromo.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.PromoProduct.Update), h.middleware.RBACMiddleware("6", "21")).Name = "Update Promo Product"
	// rPromo.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.PromoProduct.Delete), h.middleware.RBACMiddleware("6", "22")).Name = "Delete Promo Product"
	// rPromo.POST("", middleware.HandlerWrapperJson(h.handlers.PromoProduct.Create), h.middleware.RBACMiddleware("6", "23")).Name = "Create Promo Products"

	// rReport := h.server.Group("/api/v1/products/report")
	// rReport.Use(h.middleware.JWTMiddleware)
	// rReport.Use(h.middleware.AuditTrailMiddleware)
	// rReport.GET("/all", middleware.HandlerWrapperJson(h.handlers.ProductHistory.FindAll), h.middleware.RBACMiddleware("5", "19")).Name = "Find All Products"
	// rReport.GET("", middleware.HandlerWrapperJson(h.handlers.ProductHistory.Find), h.middleware.RBACMiddleware("5", "19")).Name = "Find Products"
}
