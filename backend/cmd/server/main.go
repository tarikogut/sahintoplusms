package main

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/config"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/modules/accounts"
	"github.com/sahintoplusms/backend/internal/modules/apikeys"
	"github.com/sahintoplusms/backend/internal/modules/auditlogs"
	"github.com/sahintoplusms/backend/internal/modules/auth"
	"github.com/sahintoplusms/backend/internal/modules/notifications"
	"github.com/sahintoplusms/backend/internal/modules/phonebook"
	"github.com/sahintoplusms/backend/internal/modules/pricing"
	"github.com/sahintoplusms/backend/internal/modules/providers"
	"github.com/sahintoplusms/backend/internal/modules/reports"
	"github.com/sahintoplusms/backend/internal/modules/senderids"
	"github.com/sahintoplusms/backend/internal/modules/settings"
	"github.com/sahintoplusms/backend/internal/modules/sms"
	"github.com/sahintoplusms/backend/internal/modules/smsroutes"
	"github.com/sahintoplusms/backend/internal/modules/templates"
	"github.com/sahintoplusms/backend/internal/modules/users"
	"github.com/sahintoplusms/backend/internal/modules/wallet"
	"github.com/sahintoplusms/backend/internal/pkg/database"
	"github.com/sahintoplusms/backend/internal/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.NewLogger(cfg.Log.Level)

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	db, err := database.NewPostgresDB(cfg.Database, zapLogger)
	if err != nil {
		log.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	redisClient, err := database.NewRedisClient(cfg.Redis, zapLogger)
	if err != nil {
		log.Error("Failed to connect to redis", "error", err)
		os.Exit(1)
	}
	_ = redisClient

	if err := models.AutoMigrate(db); err != nil {
		log.Error("Failed to run auto migrations", "error", err)
		os.Exit(1)
	}
	log.Info("Auto migrations completed successfully")

	seedDefaultData(db)

	providerRegistry := providers.DefaultRegistry()
	providerRegistry.Register("mock", providers.NewMockProvider())

	defaultProvider, _ := providerRegistry.Get("mock")

	authService := auth.NewService(db, redisClient, cfg)
	authHandler := auth.NewHandler(authService)

	accountsRepo := accounts.NewRepository(db)
	accountsService := accounts.NewService(accountsRepo, db)
	accountsHandler := accounts.NewHandler(accountsService)

	usersRepo := users.NewRepository(db)
	usersService := users.NewService(usersRepo, db)
	usersHandler := users.NewHandler(usersService)

	walletRepo := wallet.NewRepository(db)
	walletService := wallet.NewService(walletRepo, db)
	walletHandler := wallet.NewHandler(walletService)

	smsRepo := sms.NewRepository(db)
	smsService := sms.NewService(smsRepo, defaultProvider, db, zapLogger)
	smsHandler := sms.NewHandler(smsService)

	phonebookRepo := phonebook.NewRepository(db)
	phonebookService := phonebook.NewService(phonebookRepo, db, zapLogger)
	phonebookHandler := phonebook.NewHandler(phonebookService)

	templatesRepo := templates.NewRepository(db)
	templatesService := templates.NewService(templatesRepo, db)
	templatesHandler := templates.NewHandler(templatesService)

	senderIDsRepo := senderids.NewRepository(db)
	senderIDsService := senderids.NewService(senderIDsRepo, db)
	senderIDsHandler := senderids.NewHandler(senderIDsService)

	smsRoutesRepo := smsroutes.NewRepository(db)
	smsRoutesService := smsroutes.NewService(smsRoutesRepo, db)
	smsRoutesHandler := smsroutes.NewHandler(smsRoutesService)

	pricingRepo := pricing.NewRepository(db)
	pricingService := pricing.NewService(pricingRepo, db)
	pricingHandler := pricing.NewHandler(pricingService)

	reportsRepo := reports.NewRepository(db)
	reportsService := reports.NewService(reportsRepo, db)
	reportsHandler := reports.NewHandler(reportsService)

	auditLogsRepo := auditlogs.NewRepository(db)
	auditLogsHandler := auditlogs.NewHandler(auditLogsRepo, db)

	notificationsRepo := notifications.NewRepository(db)
	notificationsService := notifications.NewService(notificationsRepo, db)
	notificationsHandler := notifications.NewHandler(notificationsService)

	apiKeysRepo := apikeys.NewRepository(db)
	apiKeysService := apikeys.NewService(apiKeysRepo, db)
	apiKeysHandler := apikeys.NewHandler(apiKeysService)

	settingsRepo := settings.NewRepository(db)
	settingsHandler := settings.NewHandler(settingsRepo, db)

	providersHandler := providers.NewHandler(db, providerRegistry)

	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")

	authMiddleware := middleware.AuthMiddleware(cfg)

	auth.RegisterRoutes(api, authHandler, authMiddleware)

	protected := api.Group("")
	protected.Use(authMiddleware)

	accounts.RegisterRoutes(protected, accountsHandler)
	users.RegisterRoutes(protected, usersHandler)
	wallet.RegisterRoutes(protected, walletHandler)

	providers.RegisterRoutes(api, providersHandler, authMiddleware)
	sms.RegisterRoutes(api, smsHandler, authMiddleware)
	phonebook.RegisterRoutes(api, phonebookHandler, authMiddleware)
	templates.RegisterRoutes(api, templatesHandler, authMiddleware)
	senderids.RegisterRoutes(api, senderIDsHandler, authMiddleware)
	smsroutes.RegisterRoutes(api, smsRoutesHandler, authMiddleware)
	pricing.RegisterRoutes(api, pricingHandler, authMiddleware)
	reports.RegisterRoutes(api, reportsHandler, authMiddleware)
	auditlogs.RegisterRoutes(api, auditLogsHandler, authMiddleware)
	notifications.RegisterRoutes(api, notificationsHandler, authMiddleware)
	apikeys.RegisterRoutes(api, apiKeysHandler, authMiddleware)
	settings.RegisterRoutes(api, settingsHandler, authMiddleware)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Starting server", "port", cfg.Server.Port)

	if err := r.Run(addr); err != nil {
		log.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func seedDefaultData(db *gorm.DB) {
	var count int64
	db.Model(&models.Account{}).Count(&count)
	if count > 0 {
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		fmt.Printf("Failed to hash password: %v\n", err)
		return
	}

	account := models.Account{
		ID:            1,
		ParentID:      nil,
		AccountType:   models.AccountTypeAnaBayi,
		CompanyName:   "TopluSMS",
		CompanyCode:   "ANA001",
		Status:        "active",
		Country:       "Türkiye",
	}

	if err := db.Create(&account).Error; err != nil {
		fmt.Printf("Failed to create default account: %v\n", err)
		return
	}

	wallet := models.Wallet{
		AccountID:    1,
		SMSCredit:    100000,
		RedSMSCredit: 50000,
	}

	if err := db.Create(&wallet).Error; err != nil {
		fmt.Printf("Failed to create default wallet: %v\n", err)
		return
	}

	user := models.User{
		ID:        1,
		AccountID: 1,
		Username:  "admin",
		Email:     "admin@toplusms.com",
		Password:  string(hashedPassword),
		FirstName: "Admin",
		LastName:  "Admin",
		Role:      "ADMIN",
		Status:    "active",
		IsActive:  true,
	}

	if err := db.Create(&user).Error; err != nil {
		fmt.Printf("Failed to create default user: %v\n", err)
		return
	}

	fmt.Println("Default data seeded successfully: ANA BAYI account + admin user")
}
