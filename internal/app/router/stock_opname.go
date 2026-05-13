package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type stockOpname struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newStockOpname(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *stockOpname {
	return &stockOpname{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *stockOpname) initialize() {
	r := h.server.Group("/api/v1/stock-opname")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.PUT("/:ID/status", middleware.HandlerWrapperJson(h.handlers.StockOpname.UpdateStatusStockOpname)).Name = "Update Stock Opname Status"
	r.POST("/upload", middleware.HandlerWrapperJson(h.handlers.StockOpname.Upload), h.middleware.RBACMiddleware("9", "30"), middleware.BodyLimit("25MB")).Name = "Upload Stock Opname Product"
	r.GET("/:stockOpnameID/products/all", middleware.HandlerWrapperJson(h.handlers.StockOpname.FindAllProducts)).Name = "Find Stock Opname Products All"
	r.GET("/:stockOpnameID/products", middleware.HandlerWrapperJson(h.handlers.StockOpname.FindProducts), h.middleware.RBACMiddleware("9", "31")).Name = "Find Stock Opname Products"
	r.GET("/:stockOpnameID/products/export", h.handlers.StockOpname.Export, h.middleware.RBACMiddleware("9", "31")).Name = "Export Stock Opname Products"
	r.POST("/products/export-iritel", h.handlers.StockOpname.ExportIritel, h.middleware.RBACMiddleware("9", "31")).Name = "Export Stock Opname Products For IRitel"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.StockOpname.FindByID), h.middleware.RBACMiddleware("9", "31")).Name = "Find Stock Opname by ID"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.StockOpname.Find), h.middleware.RBACMiddleware("9", "31")).Name = "Find Stock Opname"
	r.GET("/products/calculation/:ID/area/:areaName", middleware.HandlerWrapperJson(h.handlers.StockOpname.FindCalculationByAreaAndProductID)).Name = "Find Stock Opname Calculation by Area and Product"
	r.POST("/products/calculation", middleware.HandlerWrapperJson(h.handlers.StockOpname.AddProductCount)).Name = "Add Stock Opname Calculation"
	r.PUT("/products/calculation", middleware.HandlerWrapperJson(h.handlers.StockOpname.UpdateProductCount)).Name = "Update Stock Opname Calculation"
	r.DELETE("/products/calculation/:ID", middleware.HandlerWrapperJson(h.handlers.StockOpname.DeleteProductCount)).Name = "Delete Stock Opname Calculation"
	r.GET("/products/:ID", middleware.HandlerWrapperJson(h.handlers.StockOpname.FindStockOpnameProductByID), h.middleware.RBACMiddleware("9", "31")).Name = "Find Stock Opname Product by ID"
}
