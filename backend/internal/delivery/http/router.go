package http

import (
	"durianpay-dashboard/docs"
	"durianpay-dashboard/internal/usecase"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(authUsecase *usecase.AuthUsecase, paymentUsecase *usecase.PaymentUsecase) *gin.Engine {
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Idempotency-Key")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize handlers
	authHandler := NewAuthHandler(authUsecase)
	paymentHandler := NewPaymentHandler(paymentUsecase)

	// Initialize Swagger
	docs.SwaggerInfo.BasePath = "/dashboard/v1"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.Schemes = []string{"http"}

	//Go Routine
	paymentHandler.StartIdempotencyKeyCleaner()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Durianpay Dashboard API is running",
		})
	})

	// Swagger endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := router.Group("/dashboard/v1")
	{
		// Authentication routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(authHandler.AuthMiddleware())
		{
			// Payment routes
			protected.GET("/payments", paymentHandler.GetPayments)
			protected.GET("/payments/:id", paymentHandler.GetPaymentByID)

			// Operation-only routes
			operationOnly := protected.Group("")
			operationOnly.Use(authHandler.RequireOperationRole())
			{
				operationOnly.PUT("/payment/:id/review", paymentHandler.ReviewPayment)
			}
		}
	}

	return router
}
