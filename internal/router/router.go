package router

import (
	"github.com/gin-gonic/gin"

	"trust-score-backend/internal/handler"
	"trust-score-backend/internal/middleware"
)

func SetupRouter(analyzerHandler *handler.AnalyzerHandler, authHandler *handler.AuthHandler, staticHandler *handler.StaticHandler, billingHandler *handler.BillingHandler, authMiddleware *middleware.AuthMiddleware) *gin.Engine {
	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", analyzerHandler.HealthCheck)

	api := r.Group("/api/v1")
	{
		// Публичные роуты аутентификации
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshTokens)
			auth.POST("/logout", authHandler.Logout)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
		}

		// Защищенные роуты
		protected := api.Group("")
		protected.Use(authMiddleware.RequireAuth())
		{
			protected.GET("/auth/me", authHandler.GetProfile)
			protected.POST("/analyze", analyzerHandler.Analyze)

			// Billing
			billing := protected.Group("/billing")
			{
				billing.GET("/plans", billingHandler.ListPlans)
				billing.GET("/info", billingHandler.GetInfo)
				billing.POST("/card", billingHandler.AddCard)
				billing.POST("/subscribe", billingHandler.Subscribe)
				billing.POST("/unsubscribe", billingHandler.Unsubscribe)
			}
		}

		// Публичные роуты (опциональная аутентификация)
		public := api.Group("")
		public.Use(authMiddleware.OptionalAuth())
		{
			// В будущем здесь могут быть роуты, которые работают как с аутентификацией, так и без неё
		}

		// Статические страницы
		api.GET("/terms", staticHandler.GetTerms)
		api.GET("/privacy", staticHandler.GetPrivacy)
	}

	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
