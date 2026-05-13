package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type role struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newRole(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *role {
	return &role{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *role) initialize() {
	r := h.server.Group("/api/v1/roles")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)
	r.GET("/:ID/permissions", middleware.HandlerWrapperJson(h.handlers.Role.GetRolePermissions), h.middleware.RBACMiddleware("2", "9")).Name = "Find role permissions"
	r.PUT("/:ID/permissions", middleware.HandlerWrapperJson(h.handlers.Role.SetRolePermissions), h.middleware.RBACMiddleware("2", "9")).Name = "Set role permissions"
	r.PUT("/:ID", middleware.HandlerWrapperJson(h.handlers.Role.UpdateRole), h.middleware.RBACMiddleware("2", "6")).Name = "Update role"
	r.DELETE("/:ID", middleware.HandlerWrapperJson(h.handlers.Role.DeleteRole), h.middleware.RBACMiddleware("2", "7")).Name = "Delete role"
	r.POST("", middleware.HandlerWrapperJson(h.handlers.Role.CreateRole), h.middleware.RBACMiddleware("2", "8")).Name = "Create role"
	r.GET("/:ID", middleware.HandlerWrapperJson(h.handlers.Role.FindRoleByID), h.middleware.RBACMiddleware("2", "5")).Name = "Find role detail"
	r.GET("", middleware.HandlerWrapperJson(h.handlers.Role.FindRoles), h.middleware.RBACMiddleware("2", "5")).Name = "Find role"
}
