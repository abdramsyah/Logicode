package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type otp struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newOTP(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *otp {
	return &otp{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *otp) initialize() {
	r := h.server.Group("/api/v1/otp")
	r.POST("/request", middleware.HandlerWrapperJson(h.handlers.OTP.Request)).Name = "Request OTP"
	r.POST("/validate", middleware.HandlerWrapperJson(h.handlers.OTP.Validate)).Name = "Validate OTP"
}
