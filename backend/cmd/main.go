// Package main provides the entry point for the Durianpay Dashboard API server.
// @title           Durianpay Dashboard API
// @version         1.0
// @description     Internal dashboard API for Customer Support and Operations teams to monitor payments
// @contact.email   adrianmilano.id@gmail.com

// @host      localhost:8080
// @BasePath  /dashboard/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT Bearer token. Format: Bearer {token}
package main

import (
	"durianpay-dashboard/internal/delivery/http"
	"durianpay-dashboard/internal/infrastructure"
	"durianpay-dashboard/internal/usecase"
	"log"
	"os"
	"time"
)

func main() {
	// Configuration
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	port := getEnv("PORT", "8080")

	// Initialize repositories
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()

	// Initialize use cases
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtSecret, 24*time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	// Setup router
	router := http.SetupRouter(authUsecase, paymentUsecase)

	// Start server
	log.Printf("Starting server on port %s", port)
	log.Printf("API available at: http://localhost:%s/dashboard/v1", port)
	log.Printf("Health check: http://localhost:%s/health", port)
	log.Printf("Swagger UI: http://localhost:%s/swagger/index.html", port)

	// Print default users for testing
	log.Println("Default users for testing:")
	log.Println("CS User: cs@durianpay.com / password123")
	log.Println("Operation User: operation@durianpay.com / password123")

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
