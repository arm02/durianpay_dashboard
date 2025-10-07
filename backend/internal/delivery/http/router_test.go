package http

import (
	"durianpay-dashboard/internal/infrastructure"
	"durianpay-dashboard/internal/usecase"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupRouter(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	assert.NotNil(t, router)
	assert.IsType(t, &gin.Engine{}, router)
}

func TestHealthEndpoint(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	assert.Equal(t, "Durianpay Dashboard API is running", response["message"])
}

func TestCORSMiddleware(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		checkHeaders   bool
	}{
		{
			name:           "OPTIONS request should return 204",
			method:         "OPTIONS",
			path:           "/dashboard/v1/auth/login",
			expectedStatus: http.StatusNoContent,
			checkHeaders:   true,
		},
		{
			name:           "GET request should have CORS headers",
			method:         "GET",
			path:           "/health",
			expectedStatus: http.StatusOK,
			checkHeaders:   true,
		},
		{
			name:           "POST request should have CORS headers",
			method:         "POST",
			path:           "/dashboard/v1/auth/login",
			expectedStatus: http.StatusBadRequest, // Will fail validation but should have CORS
			checkHeaders:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(tt.method, tt.path, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkHeaders {
				// Check CORS headers
				assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
				assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
				assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Authorization")
				assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
			}
		})
	}
}

func TestRouteRegistration(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		description    string
	}{
		{
			name:           "Health endpoint should be accessible",
			method:         "GET",
			path:           "/health",
			expectedStatus: http.StatusOK,
			description:    "Health check endpoint",
		},
		{
			name:           "Login endpoint should be accessible",
			method:         "POST",
			path:           "/dashboard/v1/auth/login",
			expectedStatus: http.StatusBadRequest, // Will fail due to missing body, but route exists
			description:    "Authentication login endpoint",
		},
		{
			name:           "Payments endpoint should require auth",
			method:         "GET",
			path:           "/dashboard/v1/payments",
			expectedStatus: http.StatusUnauthorized,
			description:    "Protected payments endpoint",
		},
		{
			name:           "Payment by ID endpoint should require auth",
			method:         "GET",
			path:           "/dashboard/v1/payments/PAY_0001",
			expectedStatus: http.StatusUnauthorized,
			description:    "Protected payment detail endpoint",
		},
		{
			name:           "Payment review endpoint should require auth",
			method:         "PUT",
			path:           "/dashboard/v1/payment/PAY_0001/review",
			expectedStatus: http.StatusUnauthorized,
			description:    "Operation-only payment review endpoint",
		},
		{
			name:           "Non-existent endpoint should return 404",
			method:         "GET",
			path:           "/dashboard/v1/nonexistent",
			expectedStatus: http.StatusNotFound,
			description:    "Non-existent endpoint",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(tt.method, tt.path, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code, tt.description)
		})
	}
}

func TestSwaggerConfiguration(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	t.Run("Router with swagger should initialize without error", func(t *testing.T) {
		assert.NotNil(t, router)
	})
}

func TestRouterMiddlewareChain(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	t.Run("Protected routes should have auth middleware", func(t *testing.T) {
		protectedRoutes := []struct {
			method string
			path   string
		}{
			{"GET", "/dashboard/v1/payments"},
			{"GET", "/dashboard/v1/payments/PAY_0001"},
			{"PUT", "/dashboard/v1/payment/PAY_0001/review"},
		}

		for _, route := range protectedRoutes {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(route.method, route.path, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code,
				"Route %s %s should require authentication", route.method, route.path)
		}
	})

	t.Run("Public routes should not require auth", func(t *testing.T) {
		publicRoutes := []struct {
			method         string
			path           string
			expectedStatus int
		}{
			{"GET", "/health", http.StatusOK},
			{"POST", "/dashboard/v1/auth/login", http.StatusBadRequest},
		}

		for _, route := range publicRoutes {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(route.method, route.path, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, route.expectedStatus, w.Code,
				"Route %s %s should not require authentication", route.method, route.path)
		}
	})
}

func TestRoutesGrouping(t *testing.T) {
	userRepo := infrastructure.NewMemoryUserRepository()
	paymentRepo := infrastructure.NewMemoryPaymentRepository()
	authUsecase := usecase.NewAuthUsecase(userRepo, "test-secret", time.Hour)
	paymentUsecase := usecase.NewPaymentUsecase(paymentRepo)

	router := SetupRouter(authUsecase, paymentUsecase)

	t.Run("API v1 routes should be grouped under /dashboard/v1", func(t *testing.T) {
		apiRoutes := []struct {
			method string
			path   string
		}{
			{"POST", "/dashboard/v1/auth/login"},
			{"GET", "/dashboard/v1/payments"},
			{"GET", "/dashboard/v1/payments/PAY_0001"},
			{"PUT", "/dashboard/v1/payment/PAY_0001/review"},
		}

		for _, route := range apiRoutes {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(route.method, route.path, nil)
			router.ServeHTTP(w, req)
			assert.NotEqual(t, http.StatusNotFound, w.Code,
				"Route %s %s should exist under /dashboard/v1 group", route.method, route.path)
		}
	})

	t.Run("Routes without /dashboard/v1 prefix should not exist", func(t *testing.T) {
		invalidRoutes := []string{
			"/auth/login",
			"/payments",
			"/payments/PAY_0001",
			"/payment/PAY_0001/review",
		}

		for _, route := range invalidRoutes {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", route, nil)
			router.ServeHTTP(w, req)
			assert.Equal(t, http.StatusNotFound, w.Code,
				"Route %s should not exist without /dashboard/v1 prefix", route)
		}
	})
}
