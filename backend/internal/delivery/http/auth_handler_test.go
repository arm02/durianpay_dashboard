package http

import (
	"bytes"
	"durianpay-dashboard/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAuthUsecase struct {
	mock.Mock
}

func (m *MockAuthUsecase) Login(req *domain.AuthRequest) (*domain.AuthResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *MockAuthUsecase) ValidateToken(tokenString string) (*domain.User, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func setupAuthTestRouter(authUsecase AuthUsecaseInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	if authUsecase != nil {
		handler := NewAuthHandler(authUsecase)
		router.POST("/auth/login", handler.Login)

		protected := router.Group("/protected")
		protected.Use(handler.AuthMiddleware())
		protected.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		operationOnly := router.Group("/operation")
		operationOnly.Use(handler.AuthMiddleware())
		operationOnly.Use(handler.RequireOperationRole())
		operationOnly.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "operation success"})
		})
	}

	return router
}

func TestAuthHandler_Login_Success(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)
	handler := NewAuthHandler(mockUsecase)

	req := &domain.AuthRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	expectedResponse := &domain.AuthResponse{
		Token: "jwt-token",
		Role:  domain.RoleCS,
	}

	mockUsecase.On("Login", req).Return(expectedResponse, nil)

	router := gin.New()
	router.POST("/login", handler.Login)

	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var response domain.AuthResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, expectedResponse.Token, response.Token)
	assert.Equal(t, expectedResponse.Role, response.Role)

	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidRequest(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)
	handler := NewAuthHandler(mockUsecase)

	router := gin.New()
	router.POST("/login", handler.Login)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("POST", "/login", bytes.NewBufferString("invalid json"))
	httpReq.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "invalid request", response["error"])
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)
	handler := NewAuthHandler(mockUsecase)

	req := &domain.AuthRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	mockUsecase.On("Login", req).Return(nil, domain.ErrInvalidCredentials)

	router := gin.New()
	router.POST("/login", handler.Login)

	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "authentication failed", response["error"])

	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_Login_InternalError(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)
	handler := NewAuthHandler(mockUsecase)

	req := &domain.AuthRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockUsecase.On("Login", req).Return(nil, errors.New("internal error"))

	router := gin.New()
	router.POST("/login", handler.Login)

	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_AuthMiddleware_Success(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:    "1",
		Email: "test@example.com",
		Role:  domain.RoleCS,
	}

	mockUsecase.On("ValidateToken", "valid-token").Return(user, nil)

	router := setupAuthTestRouter(mockUsecase)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("GET", "/protected/test", nil)
	httpReq.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_AuthMiddleware_MissingToken(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)
	router := setupAuthTestRouter(mockUsecase)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("GET", "/protected/test", nil)

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "unauthorized", response["error"])
}

func TestAuthHandler_AuthMiddleware_InvalidToken(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)

	mockUsecase.On("ValidateToken", "invalid-token").Return(nil, domain.ErrUnauthorized)

	router := setupAuthTestRouter(mockUsecase)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("GET", "/protected/test", nil)
	httpReq.Header.Set("Authorization", "Bearer invalid-token")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_RequireOperationRole_Success(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:    "2",
		Email: "op@example.com",
		Role:  domain.RoleOperation,
	}

	mockUsecase.On("ValidateToken", "operation-token").Return(user, nil)

	router := setupAuthTestRouter(mockUsecase)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("GET", "/operation/test", nil)
	httpReq.Header.Set("Authorization", "Bearer operation-token")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUsecase.AssertExpectations(t)
}

func TestAuthHandler_RequireOperationRole_Forbidden(t *testing.T) {
	mockUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:    "1",
		Email: "cs@example.com",
		Role:  domain.RoleCS,
	}

	mockUsecase.On("ValidateToken", "cs-token").Return(user, nil)

	router := setupAuthTestRouter(mockUsecase)

	w := httptest.NewRecorder()
	httpReq, _ := http.NewRequest("GET", "/operation/test", nil)
	httpReq.Header.Set("Authorization", "Bearer cs-token")

	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusForbidden, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "forbidden", response["error"])

	mockUsecase.AssertExpectations(t)
}
