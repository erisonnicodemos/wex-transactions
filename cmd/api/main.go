package main

import (
	"log"

	_ "github.com/erisonnicodemos/wex-transactions/docs"
	"github.com/erisonnicodemos/wex-transactions/internal/client"
	"github.com/erisonnicodemos/wex-transactions/internal/config"
	"github.com/erisonnicodemos/wex-transactions/internal/handler"
	"github.com/erisonnicodemos/wex-transactions/internal/repository"
	"github.com/erisonnicodemos/wex-transactions/internal/service"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	// modernc.org/sqlite is a pure-Go SQLite driver (no CGO required).
	// This eliminates the GCC dependency and allows CGO_ENABLED=0 builds.
	// Swap: replace this import + gorm.io/driver/sqlite with
	// gorm.io/driver/postgres for production PostgreSQL — zero service code changes.
	_ "modernc.org/sqlite"
)

// @title           WEX Purchase Transaction API
// @version         1.0
// @description     Stores purchase transactions in USD and retrieves them converted to any currency supported by the US Treasury Rates of Exchange.
// @contact.name    Erison Nicodemos
// @contact.email   erisonnicodemos@gmail.com
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg := config.Load()

	db := initDB(cfg.DBPath)

	repo := repository.NewSQLiteRepository(db)
	provider := client.NewTreasuryClient(cfg.TreasuryBaseURL, cfg.TreasuryTimeout)
	svc := service.NewTransactionService(repo, provider)
	h := handler.NewTransactionHandler(svc)

	router := setupRouter(h)

	log.Printf("Starting WEX Transaction API on :%s", cfg.Port)
	log.Printf("Swagger UI: http://localhost:%s/swagger/index.html", cfg.Port)
	log.Printf("Health:     http://localhost:%s/health", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDB(path string) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// AutoMigrate creates the schema on startup.
	// Production note: replace with golang-migrate or goose when switching
	// to PostgreSQL — same principle as Flyway/Liquibase in Java.
	if err := db.AutoMigrate(&repository.TransactionRecord{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}

func setupRouter(h *handler.TransactionHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health endpoint — for load balancer readiness checks.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP"})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 — versioned from day one.
	// Future breaking changes go under /api/v2 without affecting existing consumers.
	v1 := router.Group("/api/v1")
	{
		v1.POST("/transactions", h.Store)
		v1.GET("/transactions/:id", h.Retrieve)
	}

	return router
}
