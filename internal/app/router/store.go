package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type store struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newStore(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *store {
	return &store{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *store) initialize() {
	r := h.server.Group("/api/v1/stores")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("/all", middleware.HandlerWrapperJson(h.handlers.Store.FindAll)).Name = "Find all stores"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Store.Update), h.middleware.RBACMiddleware("3", "11")).Name = "Update store"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Store.Delete), h.middleware.RBACMiddleware("3", "12")).Name = "Delete store"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Store.Create), h.middleware.RBACMiddleware("3", "13")).Name = "Create store"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Store.FindByID), h.middleware.RBACMiddleware("3", "10")).Name = "Find store detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Store.Find), h.middleware.RBACMiddleware("3", "10")).Name = "Find store"

	v2 := h.server.Group("/api/v2/stores")
	v2.Use(h.middleware.JWTMiddleware)
	v2.Use(h.middleware.AuditTrailMiddleware)
	v2.GET("/all", middleware.HandlerWrapperJson(h.handlers.Store.FindAll)).Name = "Find all stores"
	v2.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Store.Update), h.middleware.RBACMiddleware("3", "11")).Name = "Update store"
}
