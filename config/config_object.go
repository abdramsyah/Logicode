package config

type ConfigObject struct {
	AppHost          string `mapstructure:"APP_HOST"`
	AppPort          int    `mapstructure:"APP_PORT"`
	AppName          string `mapstructure:"APP_NAME"`
	AppLogLevel      string `mapstructure:"APP_LOG_LEVEL"`
	AppMigrationPath string `mapstructure:"APP_MIGRATION_PATH"`
	AppEnv           string `mapstructure:"APP_ENV"`
	DumpRequest      string `mapstructure:"SHOW_REQUEST"`
	AllowOrigins     string `mapstructure:"ALLOW_ORIGINS"`
	LoginURL         string `mapstructure:"LOGIN_URL"`
	TempFilePath     string `mapstructure:"TEMP_FILE_PATH"`
	//	DB
	DBHost        string `mapstructure:"DB_HOST"`
	DBPort        int    `mapstructure:"DB_PORT"`
	DBName        string `mapstructure:"DB_NAME"`
	DBUsername    string `mapstructure:"DB_USERNAME"`
	DBPassword    string `mapstructure:"DB_PASSWORD"`
	DBMaxPoolSize int    `mapstructure:"DB_MAX_POOL_SIZE"`
	DBBatchSize   int    `mapstructure:"DB_BATCH_SIZE"`
	//	Redis
	RedisHost                  string `mapstructure:"REDIS_HOST"`
	RedisPort                  int    `mapstructure:"REDIS_PORT"`
	RedisDialConnectTimeout    string `mapstructure:"REDIS_DIAL_CONNECT_TIMEOUT"`
	RedisReadTimeout           string `mapstructure:"REDIS_READ_TIMEOUT"`
	RedisWriteTimeout          string `mapstructure:"REDIS_WRITE_TIMEOUT"`
	RedisIdleTimeout           string `mapstructure:"REDIS_IDLE_TIMEOUT"`
	RedisConnLifetimeMax       string `mapstructure:"REDIS_CONN_LIFETIME_MAX"`
	RedisConnIdleMax           int    `mapstructure:"REDIS_CONN_IDLE_MAX"`
	RedisConnActiveMax         int    `mapstructure:"REDIS_CONN_ACTIVE_MAX"`
	RedisIsWait                bool   `mapstructure:"REDIS_IS_WAIT"`
	RedisNamespace             string `mapstructure:"REDIS_NAMESPACE"`
	RedisPassword              string `mapstructure:"REDIS_PASSWORD"`
	RedisLockerTries           int    `mapstructure:"REDIS_LOCKER_TRIES"`
	RedisLockerTriesRetryDelay string `mapstructure:"REDIS_LOCKER_TRIES_RETRY_DELAY"`
	RedisLockerExpiry          string `mapstructure:"REDIS_LOCKER_EXPIRY"`
	//	Casbin
	CasbinModelPath            string `mapstructure:"CASBIN_MODEL_PATH"`
	CasbinPolicyReloadDuration string `mapstructure:"CASBIN_POLICY_RELOAD_DURATION"`
	CasbinAutoMigrateTable     string `mapstructure:"CASBIN_AUTO_MIGRATE_TABLE"`
	//	JWT
	JwtAccessSecret  string `mapstructure:"JWT_ACCESS_SECRET"`
	JwtRefreshSecret string `mapstructure:"JWT_REFRESH_SECRET"`
	JwtAccessTtl     string `mapstructure:"JWT_ACCESS_TTL"`
	JwtRefreshTtl    string `mapstructure:"JWT_REFRESH_TTL"`
	//	Email Setting
	MailSmtpHost     string `mapstructure:"MAIL_SMTP_HOST"`
	MailSmtpPort     int    `mapstructure:"MAIL_SMTP_PORT"`
	MailSenderName   string `mapstructure:"MAIL_SENDER_NAME"`
	MailAuth         string `mapstructure:"MAIL_AUTH"`
	MailAuthPassword string `mapstructure:"MAIL_AUTH_PASSWORD"`
	MailAlias        string `mapstructure:"MAIL_ALIAS"`
	//	Forgot password
	ForgotPasswordMaxRetry string `mapstructure:"FORGOT_PASSWORD_MAX_RETRY"`
	ForgotPasswordInterval int    `mapstructure:"FORGOT_PASSWORD_INTERVAL"`
	ForgotPasswordURL      string `mapstructure:"FORGOT_PASSWORD_URL"`
	//External APP
	ExternalAppWriteXls string `mapstructure:"EXTERNAL_APP_WRITE_XLS"`
	//Xendit Config
	XenditUrl                        string `mapstructure:"XENDIT_URL"`
	XenditApiVersion                 string `mapstructure:"XENDIT_API_VERSION"`
	XenditCreteQrCodePath            string `mapstructure:"XENDIT_CREATE_QRCODE_PATH"`
	XenditApiKeySecret               string `mapstructure:"XENDIT_API_KEY_SECRET"`
	XenditApiUsername                string `mapstructure:"XENDIT_API_USERNAME"`
	XenditQrisCallbackUrl            string `mapstructure:"XENDIT_QRIS_CALLBACK_URL"`
	XenditQrisSessionTimeoutInMinute int    `mapstructure:"XENDIT_QRIS_SESSION_TIMEOUT_IN_MINUTE"`
}
