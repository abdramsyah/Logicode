package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type health struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newHealth(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *health {
	return &health{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *health) initialize() {
	g := h.server.Group("/health")
	g.GET("/check", middleware.HandlerWrapperJson(h.handlers.Health.Check))
}
