package router

import (
	"retail-pos-be/internal/app/handler"
	"retail-pos-be/internal/app/middleware"

	"github.com/labstack/echo/v4"
)

type qris struct {
	server     *echo.Echo
	handlers   handler.Handlers
	middleware *middleware.CustomMiddleware
}

func newQris(server *echo.Echo, handlers handler.Handlers, middleware *middleware.CustomMiddleware) *qris {
	return &qris{
		server:     server,
		handlers:   handlers,
		middleware: middleware,
	}
}

func (h *qris) initialize() {

	r := h.server.Group("/api/v1/qris")
	r.Use(h.middleware.JWTMiddleware)
	r.Use(h.middleware.AuditTrailMiddleware)

	//Generate QR Code
	r.POST("/generate", middleware.HandlerWrapperJson(h.handlers.Qris.Generate)).Name = "Generate QR Code"

	//Check QR Code Status
	r.GET("/check_payment_status/:ID", middleware.HandlerWrapperJson(h.handlers.Qris.XenditQrCodeCheckStatus)).Name = "Check status QR Code"

	//Callback QR Code Payment
	rx := h.server.Group("/api/v1/xendit")
	rx.POST("/transaction/callback", middleware.XenditHandlerWrapperJson(h.handlers.Qris.XenditQrCodeCallback)).Name = "Callback QR Code Xendit Payment"
}
