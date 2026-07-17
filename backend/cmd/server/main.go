package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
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
	"github.com/sahintoplusms/backend/internal/modules/documents"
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
	_ = logger.NewLogger(cfg.Log.Level)

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	db, err := database.NewPostgresDB(cfg.Database, zapLogger)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	redisClient, err := database.NewRedisClient(cfg.Redis, zapLogger)
	if err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	_ = redisClient

	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run auto migrations: %v", err)
	}
	log.Println("Auto migrations completed successfully")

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

	documentsRepo := documents.NewRepository(db)
	documentsService := documents.NewService(documentsRepo, db)
	documentsHandler := documents.NewHandler(documentsService)

	app := fiber.New(fiber.Config{
		AppName:      "TopluSMS API",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success":     false,
				"error":       err.Error(),
				"status_code": code,
			})
		},
	})

	app.Use(recover.New())
	app.Use(middleware.CORSMiddleware())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")

	authMiddleware := middleware.AuthMiddleware(cfg, db)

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
	documents.RegisterRoutes(api, documentsHandler, authMiddleware)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Starting server on port %s", cfg.Server.Port)

	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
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

	bayiAccount := models.Account{
		ID:            2,
		ParentID:      uintPtr(1),
		AccountType:   models.AccountTypeBayi,
		CompanyName:   "Bayi Demo",
		CompanyCode:   "BAYI001",
		Phone:         "5321112233",
		Email:         "bayi@toplusms.com",
		Status:        "active",
		Country:       "Türkiye",
	}

	if err := db.Create(&bayiAccount).Error; err != nil {
		fmt.Printf("Failed to create bayi account: %v\n", err)
		return
	}

	if err := db.Create(&models.Wallet{AccountID: 2, SMSCredit: 50000, RedSMSCredit: 25000}).Error; err != nil {
		fmt.Printf("Failed to create bayi wallet: %v\n", err)
		return
	}

	musteriAccount := models.Account{
		ID:            3,
		ParentID:      uintPtr(2),
		AccountType:   models.AccountTypeMusteri,
		CompanyName:   "Müşteri Demo",
		CompanyCode:   "MUS001",
		Phone:         "5333334455",
		Email:         "musteri@toplusms.com",
		Status:        "active",
		Country:       "Türkiye",
	}

	if err := db.Create(&musteriAccount).Error; err != nil {
		fmt.Printf("Failed to create musteri account: %v\n", err)
		return
	}

	if err := db.Create(&models.Wallet{AccountID: 3, SMSCredit: 10000, RedSMSCredit: 5000}).Error; err != nil {
		fmt.Printf("Failed to create musteri wallet: %v\n", err)
		return
	}

	adminUser := models.User{
		ID:        1,
		AccountID: 1,
		Username:  "admin",
		Email:     "admin@toplusms.com",
		Password:  string(hashedPassword),
		FirstName: "Admin",
		LastName:  "Admin",
		Phone:     "5001112233",
		Role:      "ADMIN",
		Status:    "active",
		IsActive:  true,
	}
	if err := db.Create(&adminUser).Error; err != nil {
		fmt.Printf("Failed to create admin user: %v\n", err)
		return
	}

	bayiUser := models.User{
		ID:        2,
		AccountID: 2,
		Username:  "bayi",
		Email:     "bayi@toplusms.com",
		Password:  string(hashedPassword),
		FirstName: "Bayi",
		LastName:  "Kullanıcı",
		Phone:     "5321112233",
		Role:      "BAYI",
		Status:    "active",
		IsActive:  true,
	}
	if err := db.Create(&bayiUser).Error; err != nil {
		fmt.Printf("Failed to create bayi user: %v\n", err)
		return
	}

	musteriUser := models.User{
		ID:        3,
		AccountID: 3,
		Username:  "musteri",
		Email:     "musteri@toplusms.com",
		Password:  string(hashedPassword),
		FirstName: "Müşteri",
		LastName:  "Kullanıcı",
		Phone:     "5333334455",
		Role:      "MUSTERI",
		Status:    "active",
		IsActive:  true,
	}
	if err := db.Create(&musteriUser).Error; err != nil {
		fmt.Printf("Failed to create musteri user: %v\n", err)
		return
	}

	fmt.Println("Default data seeded: ANA BAYI (admin) + BAYI (bayi) + MUSTERI (musteri)")
}

func uintPtr(n uint) *uint {
	return &n
}

func init() {
	os.Setenv("TZ", "Europe/Istanbul")
}
