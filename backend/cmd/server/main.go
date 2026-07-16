package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sahintoplusms/backend/internal/config"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/database"
	"github.com/sahintoplusms/backend/internal/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	migrateFlag := flag.Bool("migrate", false, "Run database migrations")
	seedFlag := flag.Bool("seed", false, "Seed database with initial data")
	flag.Parse()

	cfg := config.Load()

	log := logger.NewLogger(cfg.Log.Level)

	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	db, err := database.NewPostgresDB(cfg.Database, zapLogger)
	if err != nil {
		log.Error("Failed to connect to database", zap.Error(err))
		os.Exit(1)
	}

	redisClient, err := database.NewRedisClient(cfg.Redis, zapLogger)
	if err != nil {
		log.Error("Failed to connect to redis", zap.Error(err))
		os.Exit(1)
	}
	_ = redisClient

	if *migrateFlag {
		if err := models.AutoMigrate(db); err != nil {
			log.Error("Failed to run migrations", zap.Error(err))
			os.Exit(1)
		}
		log.Info("Migrations completed successfully")
		return
	}

	if *seedFlag {
		log.Info("Seeding database...")
		return
	}

	gin.SetMode(cfg.Server.Mode)

	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Starting server", zap.String("port", cfg.Server.Port))

	if err := router.Run(addr); err != nil {
		log.Error("Failed to start server", zap.Error(err))
		os.Exit(1)
	}
}
