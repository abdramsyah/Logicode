package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/handler"
	cmiddleware "retail-pos-be/internal/app/middleware"
	"retail-pos-be/internal/app/router"
	"retail-pos-be/internal/app/service"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/spf13/cast"
	"github.com/ucarion/urlpath"
	"go.uber.org/zap"
)

// IServer interface for server
type IServer interface {
	StartApp()
}

type server struct {
	opt      commons.Options
	services *service.Services
}

type requestBodyException struct {
	URL    string
	Method string
}

// NewServer create object server
func NewServer(opt commons.Options, services *service.Services) IServer {
	return &server{
		opt:      opt,
		services: services,
	}
}

func initHandler(opt commons.Options, services *service.Services) (handlers handler.Handlers) {
	hOpt := handler.HandlerOption{
		Options:  opt,
		Services: services,
	}

	healthHandler := handler.HealthHandler{
		HandlerOption: hOpt,
	}
	authHandler := handler.AuthHandler{
		HandlerOption: hOpt,
	}
	otpHandler := handler.OTPHandler{
		HandlerOption: hOpt,
	}
	roleHandler := handler.RoleHandler{
		HandlerOption: hOpt,
	}
	storeHandler := handler.StoreHandler{
		HandlerOption: hOpt,
	}
	userHandler := handler.UserHandler{
		HandlerOption: hOpt,
	}
	paymentMethodHandler := handler.PaymentMethodHandler{
		HandlerOption: hOpt,
	}
	permissionGroupHandler := handler.PermissionGroupHandler{
		HandlerOption: hOpt,
	}
	productHandler := handler.ProductHandler{
		HandlerOption: hOpt,
	}
	promoProductHandler := handler.PromoProductHandler{
		HandlerOption: hOpt,
	}
	qrisHandler := handler.QrisHandler{
		HandlerOption: hOpt,
	}
	orderHandler := handler.OrderHandler{
		HandlerOption: hOpt,
	}
	providerMerchantHandler := handler.ProviderMerchantHandler{
		HandlerOption: hOpt,
	}
	productHistoryHandler := handler.ProductHistoryHandler{
		HandlerOption: hOpt,
	}
	shippingHandler := handler.ShippingHandler{
		HandlerOption: hOpt,
	}
	stockOpnameHandler := handler.StockOpnameHandler{
		HandlerOption: hOpt,
	}
	pendingTransactionHandler := handler.PendingTransactionHandler{
		HandlerOption: hOpt,
	}
	customerHandler := handler.CustomerHandler{
		HandlerOption: hOpt,
	}
	supplierHandler := handler.SupplierHandler{
		HandlerOption: hOpt,
	}
	salesHandler := handler.SalesHandler{
		HandlerOption: hOpt,
	}
	purchaseHandler := handler.PurchaseHandler{
		HandlerOption: hOpt,
	}

	handlers = handler.Handlers{
		Health:             healthHandler,
		Auth:               authHandler,
		OTP:                otpHandler,
		Role:               roleHandler,
		Store:              storeHandler,
		User:               userHandler,
		PaymentMethod:      paymentMethodHandler,
		PermissionGroup:    permissionGroupHandler,
		Product:            productHandler,
		PromoProduct:       promoProductHandler,
		Qris:               qrisHandler,
		Order:              orderHandler,
		ProviderMerchant:   providerMerchantHandler,
		ProductHistory:     productHistoryHandler,
		StockOpname:        stockOpnameHandler,
		PendingTransaction: pendingTransactionHandler,
		Customer:           customerHandler,
		Supplier:           supplierHandler,
		Sales:              salesHandler,
		Purchase:           purchaseHandler,
		Shipping:           shippingHandler,
	}
	return
}

func (s *server) StartApp() {
	e := echo.New()
	// Middleware
	e.Use(middleware.Recover())
	if cast.ToBool(s.opt.Config.DumpRequest) {
		e.Use(middleware.BodyDump(func(c echo.Context, reqBody, resBody []byte) {
			urlString := c.Request().URL.String()
			var bodyString string
			var contain bool
			var requestBodyExceptions []requestBodyException
			// URL exception to print request body
			requestBodyExceptions = append(requestBodyExceptions, requestBodyException{
				URL:    "/api/v1/auth/login",
				Method: "POST",
			})
			requestBodyExceptions = append(requestBodyExceptions, requestBodyException{
				URL:    "/api/v1/products/upload",
				Method: "POST",
			})
			requestBodyExceptions = append(requestBodyExceptions, requestBodyException{
				URL:    "/api/v1/stock-opname/upload",
				Method: "POST",
			})

			for _, e := range requestBodyExceptions {
				var path = urlpath.New(e.URL)
				_, ok := path.Match(urlString)
				if ok && (c.Request().Method == e.Method) {
					contain = true
					break
				}
			}
			// Dump request body except urlExceptions
			if !contain {
				bodyString = string(reqBody)
			}
			s.opt.Logger.Info("Intercept request",
				zap.String("method", c.Request().Method),
				zap.String("uri", urlString),
				zap.String("ip", c.Request().RemoteAddr),
				zap.String("body", bodyString),
			)
		}))
	}

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: strings.Split(s.opt.Config.AllowOrigins, ","),
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAccessControlAllowOrigin,
			echo.HeaderAuthorization,
			"CoreAccessToken",
			"CoreAuthID"},
		MaxAge:       600,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
	}))

	// Initialize Casbin Policy
	if s.opt.Rbac != nil {
		s.opt.Rbac.StartAutoLoadPolicy(cast.ToDuration(s.opt.Config.CasbinPolicyReloadDuration))
		defer s.opt.Rbac.StopAutoLoadPolicy()
	}

	idleConnectionClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt)
		<-sigint

		s.opt.Logger.Info("[API] Server is shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// We received an interrupt signal, shut down.
		if err := e.Shutdown(ctx); err != nil {
			s.opt.Logger.Error("[API] Fail to shutting down",
				zap.Error(err),
			)
		}
		close(idleConnectionClosed)
	}()

	srvAddr := fmt.Sprintf("%s:%d", s.opt.Config.AppHost, s.opt.Config.AppPort)

	handlers := initHandler(s.opt, s.services)
	customMiddleware := cmiddleware.NewCustomMiddleware(s.opt, s.services)
	routers := router.NewRouter(e, handlers, customMiddleware)
	routers.Initialize()

	s.opt.Logger.Info(fmt.Sprintf("[API] HTTP serve at %s", srvAddr))
	if err := e.Start(srvAddr); err != nil {
		s.opt.Logger.Error("[API] Fail to start listen and server",
			zap.Error(err),
		)
	}

	<-idleConnectionClosed
	s.opt.Logger.Info("[API] Bye")
}
