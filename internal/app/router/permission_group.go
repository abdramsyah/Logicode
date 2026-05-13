package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type permissionGroup struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newPermissionGroup(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *permissionGroup {
	return &permissionGroup{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *permissionGroup) initialize() {
	p := h.server.Group("/api/v1/permission-groups")
	p.Use(h.middleware.JWTMiddleware)
	p.Use(h.middleware.AuditTrailMiddleware)
	p.GET("", middleware.HandlerWrapperJson(h.handlers.PermissionGroup.FindPermissionGroups)).Name = "Find permission groups"
}
