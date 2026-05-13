package cmd

import (
	"fmt"
	"os"
	"retail-pos-be/config"
	"retail-pos-be/internal/app/appcontext"
	"retail-pos-be/internal/app/commons"
	"retail-pos-be/internal/app/pkg/email"
	"retail-pos-be/internal/app/pkg/pg/xendit"
	"retail-pos-be/internal/app/repository"
	"retail-pos-be/internal/app/server"
	"retail-pos-be/internal/app/service"
	"retail-pos-be/pkg/cache"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var levelMapper = map[string]zapcore.Level{
	"debug":  zapcore.DebugLevel,
	"info":   zapcore.InfoLevel,
	"warn":   zapcore.WarnLevel,
	"error":  zapcore.ErrorLevel,
	"dpanic": zapcore.DPanicLevel,
	"panic":  zapcore.PanicLevel,
	"fatal":  zapcore.FatalLevel,
}

func initLogger(cfg config.ConfigObject) *zap.Logger {
	var level zapcore.Level
	if lvl, ok := levelMapper[cfg.AppLogLevel]; ok {
		level = lvl
	} else {
		level = zapcore.InfoLevel
	}

	loggerCfg := zap.Config{
		Encoding:         "json",
		Level:            zap.NewAtomicLevelAt(level),
		OutputPaths:      []string{"stderr"},
		ErrorOutputPaths: []string{"stderr"},
		EncoderConfig: zapcore.EncoderConfig{
			MessageKey: "message",

			LevelKey:    "level",
			EncodeLevel: zapcore.CapitalLevelEncoder,

			TimeKey:    "time",
			EncodeTime: zapcore.RFC3339NanoTimeEncoder,

			CallerKey:    "caller",
			EncodeCaller: zapcore.ShortCallerEncoder,
		},
	}
	logger, _ := loggerCfg.Build()
	return logger
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "api",
	Short: "A brief description of your application",
	Long:  `A longer description that spans multiple lines and likely contains examples and usage of using your application.`,
	Run: func(cmd *cobra.Command, args []string) {
		start()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()
}

func initRepository(repoOption repository.Option) *repository.Repository {
	repositories := repository.Repository{
		User:               repository.NewUserRepository(repoOption),
		PermissionGroup:    repository.NewPermissionGroupRepository(repoOption),
		Permission:         repository.NewPermissionRepository(repoOption),
		AuditTrail:         repository.NewAuditTrailRepository(repoOption),
		Role:               repository.NewRoleRepository(repoOption),
		Store:              repository.NewStoreRepository(repoOption),
		ForgotPassword:     repository.NewForgotPasswordRepository(repoOption),
		OTP:                repository.NewOTPRepository(repoOption),
		PaymentMethod:      repository.NewPaymentMethodRepository(repoOption),
		Product:            repository.NewProductRepository(repoOption),
		PromoProduct:       repository.NewPromoProductRepository(repoOption),
		ProviderMerchant:   repository.NewProviderMerchantRepository(repoOption),
		Order:              repository.NewOrderRepository(repoOption),
		ProductHistory:     repository.NewProductHistoryRepository(repoOption),
		StockOpname:        repository.NewStockOpnameRepository(repoOption),
		QrisPayment:        repository.NewQrisPaymentRepository(repoOption),
		PendingTransaction: repository.NewPendingTransactionRepository(repoOption),
		Customer:           repository.NewCustomerRepository(repoOption),
		Supplier:           repository.NewSupplierRepository(repoOption),
		Sales:              repository.NewSalesRepository(repoOption),
		Purchase:           repository.NewPurchaseRepository(repoOption),
		Shipping:           repository.NewShippingRepository(repoOption),
	}
	return &repositories
}

func initService(serviceOption service.Option) *service.Services {
	services := service.Services{
		Health:             service.NewHealthService(serviceOption),
		Auth:               service.NewAuthService(serviceOption),
		OTP:                service.NewOTPService(serviceOption),
		AuditTrail:         service.NewAuditTrailService(serviceOption),
		User:               service.NewUserService(serviceOption),
		Role:               service.NewRoleService(serviceOption),
		Store:              service.NewStoreService(serviceOption),
		PaymentMethod:      service.NewPaymentMethodService(serviceOption),
		PermissionGroup:    service.NewPermissionGroupService(serviceOption),
		Permission:         service.NewPermissionService(serviceOption),
		Product:            service.NewProductService(serviceOption),
		PromoProduct:       service.NewPromoProductService(serviceOption),
		Qris:               service.NewQrisService(serviceOption),
		Order:              service.NewOrderService(serviceOption),
		ProviderMerchant:   service.NewProviderMerchantService(serviceOption),
		ProductHistory:     service.NewProductHistoryService(serviceOption),
		StockOpname:        service.NewStockOpnameService(serviceOption),
		PendingTransaction: service.NewPendingTransactionService(serviceOption),
		Customer:           service.NewCustomerService(serviceOption),
		Supplier:           service.NewSupplierService(serviceOption),
		Sales:              service.NewSalesService(serviceOption),
		Purchase:           service.NewPurchaseService(serviceOption),
		Shipping:           service.NewShippingService(serviceOption),
	}
	return &services
}

func start() {
	cfg := config.Config()
	logger := initLogger(cfg)

	app := appcontext.NewAppContext(cfg)

	opt := commons.InitCommonOptions(
		commons.WithConfig(cfg),
		commons.WithLogger(logger),
		commons.WithDB(app),
		commons.WithCache(app),
		commons.WithRBAC(app),
	)

	if len(opt.Errors) > 0 {
		logger.Fatal("Init common options error",
			zap.Any("context", opt.Errors),
		)
		return
	}

	repos := initRepository(repository.Option{
		Options: *opt,
	})

	cachePkg := cache.NewCache(opt.CachePool)
	emailSvcPkg := email.NewEmailService(&opt.Config)
	xenditSvcPkg := xendit.NewXenditService(&opt.Config)

	services := initService(service.Option{
		Options:       *opt,
		Repository:    repos,
		Cache:         cachePkg,
		EMailService:  emailSvcPkg,
		XenditService: xenditSvcPkg,
	})

	srv := server.NewServer(*opt, services)

	// run app
	srv.StartApp()
}
