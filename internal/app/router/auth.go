package router

import (
	"github.com/labstack/echo/v4"
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"
)

type auth struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newAuth(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *auth {
	return &auth{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *auth) initialize() {
	g := h.server.Group("/api/v1/auth")
	g.POST("/login", middleware.HandlerWrapperJson(h.handlers.Auth.Login))
	g.POST("/refresh", middleware.HandlerWrapperJson(h.handlers.Auth.RefreshToken))

	g.POST("/forgot-password", middleware.HandlerWrapperJson(h.handlers.Auth.ForgotPassword))
	g.POST("/forgot-password/process", middleware.HandlerWrapperJson(h.handlers.Auth.ForgotPasswordProcess))
	g.POST("/forgot-password/check-token", middleware.HandlerWrapperJson(h.handlers.Auth.ForgotPasswordCheckToken))

	g.Use(h.middleware.JWTMiddleware)
	g.Use(h.middleware.AuditTrailMiddleware)
	g.GET("/logout", middleware.HandlerWrapperJson(h.handlers.Auth.Logout)).Name = "Logout"
}
