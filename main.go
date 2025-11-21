package main

import (
	"log"

	"trust-score-backend/internal/config"
	"trust-score-backend/internal/database"
	"trust-score-backend/internal/handler"
	"trust-score-backend/internal/middleware"
	"trust-score-backend/internal/router"
	"trust-score-backend/internal/service"
	"trust-score-backend/internal/utils"
)

func main() {
	cfg := config.Load()

	// Инициализация MongoDB
	db, err := database.InitMongoDB(cfg.MongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// Инициализация JWT менеджера
	jwtManager := utils.NewJWTManager(cfg.JWTSecretKey, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)

	// Инициализация сервисов
	scraperService := service.NewScraperService()
	openRouterService := service.NewOpenRouterService(cfg.OpenRouterAPIKey, cfg.OpenRouterAPIURL)
	groqService := service.NewGroqService(cfg.GroqAPIKey, cfg.GroqAPIURL)
	mlService := service.NewMLService(cfg.MLModelURL)
	analyzerService := service.NewAnalyzerService(scraperService, openRouterService, groqService, mlService)
	emailService := service.NewEmailService(cfg)
	authService := service.NewMongoAuthService(db, jwtManager, emailService)
	billingService := service.NewBillingService(db, jwtManager)

	// Инициализация middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	// Инициализация обработчиков
	analyzerHandler := handler.NewAnalyzerHandler(analyzerService)
	authHandler := handler.NewAuthHandler(authService)
	staticHandler := handler.NewStaticHandler()
	billingHandler := handler.NewBillingHandler(billingService)

	// Настройка роутера
	r := router.SetupRouter(analyzerHandler, authHandler, staticHandler, billingHandler, authMiddleware)

	log.Printf("Starting server on port %s...", cfg.Port)
	log.Printf("Using MongoDB at: %s", cfg.MongoURI)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
