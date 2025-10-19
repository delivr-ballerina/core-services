package main

import (
	"log"
	"time"

	"github.com/delivr-ballerina/core-services/user-service/internal/config"
	"github.com/delivr-ballerina/core-services/user-service/internal/handler"
	"github.com/delivr-ballerina/core-services/user-service/internal/middleware"
	"github.com/delivr-ballerina/core-services/user-service/internal/model"
	"github.com/delivr-ballerina/core-services/user-service/internal/repository"
	"github.com/delivr-ballerina/core-services/user-service/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Println("🚀 Starting User Service...")
	log.Printf("Environment: %s", cfg.Environment)
	log.Printf("Port: %s", cfg.Port)

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect to database
	db, err := connectDatabase(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	log.Println("✅ Database connected successfully")

	// Auto-migrate database schema
	if err := migrateDatabase(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("✅ Database schema migrated successfully")

	// Initialize layers
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Setup router
	router := setupRouter(cfg, userHandler)

	// Start server
	log.Printf("🌐 User Service listening on port %s", cfg.Port)
	log.Printf("📝 API Docs: http://localhost:%s/health", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func connectDatabase(cfg *config.Config) (*gorm.DB, error) {
	// Configure GORM logger
	gormLogger := logger.Default
	if cfg.LogLevel == "debug" {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	// Connect to PostgreSQL
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		return nil, err
	}

	// Get underlying SQL database
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

func migrateDatabase(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Address{},
		&model.UserPreferences{},
	)
}

func setupRouter(cfg *config.Config, userHandler *handler.UserHandler) *gin.Engine {
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg.AllowedOrigins))

	// Health check (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "user-service",
			"version": "1.0.0",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Public routes (no auth required for development)
		// In production, these would be protected by Asgardeo
		users := api.Group("/users")
		{
			// User profile routes
			users.GET("/me", middleware.SimpleAuthMiddleware(), userHandler.GetCurrentUser)
			users.PUT("/me", middleware.SimpleAuthMiddleware(), userHandler.UpdateCurrentUser)
			users.DELETE("/me", middleware.SimpleAuthMiddleware(), userHandler.DeleteCurrentUser)

			// Address routes
			users.GET("/me/addresses", middleware.SimpleAuthMiddleware(), userHandler.GetAddresses)
			users.POST("/me/addresses", middleware.SimpleAuthMiddleware(), userHandler.AddAddress)
			users.PUT("/me/addresses/:id", middleware.SimpleAuthMiddleware(), userHandler.UpdateAddress)
			users.DELETE("/me/addresses/:id", middleware.SimpleAuthMiddleware(), userHandler.DeleteAddress)

			// Preferences routes
			users.GET("/me/preferences", middleware.SimpleAuthMiddleware(), userHandler.GetPreferences)
			users.PUT("/me/preferences", middleware.SimpleAuthMiddleware(), userHandler.UpdatePreferences)

			// Admin route (list all users)
			users.GET("", middleware.SimpleAuthMiddleware(), userHandler.ListUsers)
		}
	}

	return router
}
