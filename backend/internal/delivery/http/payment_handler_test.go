package http

import (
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

// Mock PaymentUsecase
type MockPaymentUsecase struct {
	mock.Mock
}

func (m *MockPaymentUsecase) GetPayments(filter domain.PaymentFilter) (*domain.PaymentListResponse, error) {
	args := m.Called(filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PaymentListResponse), args.Error(1)
}

func (m *MockPaymentUsecase) GetPaymentByID(id string) (*domain.Payment, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Payment), args.Error(1)
}

func (m *MockPaymentUsecase) ReviewPayment(paymentID string, userID string, user *domain.User) error {
	args := m.Called(paymentID, userID, user)
	return args.Error(0)
}

func setupPaymentTestRouter(paymentUsecase PaymentUsecaseInterface, authUsecase AuthUsecaseInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	if paymentUsecase != nil && authUsecase != nil {
		authHandler := NewAuthHandler(authUsecase)
		paymentHandler := NewPaymentHandler(paymentUsecase)

		// Setup protected routes
		protected := router.Group("/api")
		protected.Use(authHandler.AuthMiddleware())

		protected.GET("/payments", paymentHandler.GetPayments)
		protected.GET("/payments/:id", paymentHandler.GetPaymentByID)

		operationOnly := protected.Group("/")
		operationOnly.Use(authHandler.RequireOperationRole())
		operationOnly.POST("/payments/:id/review", paymentHandler.ReviewPayment)
	}

	return router
}

func TestPaymentHandler_GetPayments_Success(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	// Setup mocks
	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}
	mockAuthUsecase.On("ValidateToken", "valid-token").Return(user, nil)

	expectedResponse := &domain.PaymentListResponse{
		Payments: []domain.Payment{
			{ID: "PAY_001", Status: domain.StatusCompleted},
		},
		Summary: domain.PaymentSummary{
			Total:      1,
			Completed:  1,
			Processing: 0,
			Failed:     0,
		},
		Page:  1,
		Limit: 10,
		Total: 1,
	}

	mockPaymentUsecase.On("GetPayments", mock.AnythingOfType("domain.PaymentFilter")).Return(expectedResponse, nil)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response domain.PaymentListResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response.Payments, 1)
	assert.Equal(t, "PAY_001", response.Payments[0].ID)

	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_GetPayments_WithFilters(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}
	mockAuthUsecase.On("ValidateToken", "valid-token").Return(user, nil)

	expectedResponse := &domain.PaymentListResponse{
		Payments: []domain.Payment{},
		Summary: domain.PaymentSummary{
			Total:      0,
			Completed:  0,
			Processing: 0,
			Failed:     0,
		},
		Page:  1,
		Limit: 10,
		Total: 0,
	}

	mockPaymentUsecase.On("GetPayments", mock.AnythingOfType("domain.PaymentFilter")).Return(expectedResponse, nil)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments?status=completed&page=2&limit=20", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_GetPayments_Unauthorized(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPaymentHandler_GetPayments_InternalError(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}
	mockAuthUsecase.On("ValidateToken", "valid-token").Return(user, nil)
	mockPaymentUsecase.On("GetPayments", mock.AnythingOfType("domain.PaymentFilter")).Return(nil, errors.New("internal error"))

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_GetPaymentByID_Success(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}
	mockAuthUsecase.On("ValidateToken", "valid-token").Return(user, nil)

	expectedPayment := &domain.Payment{
		ID:     "PAY_001",
		Status: domain.StatusCompleted,
		Amount: 10000,
	}
	mockPaymentUsecase.On("GetPaymentByID", "PAY_001").Return(expectedPayment, nil)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments/PAY_001", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response domain.Payment
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "PAY_001", response.ID)
	assert.Equal(t, domain.StatusCompleted, response.Status)

	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_GetPaymentByID_NotFound(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}
	mockAuthUsecase.On("ValidateToken", "valid-token").Return(user, nil)
	mockPaymentUsecase.On("GetPaymentByID", "PAY_999").Return(nil, domain.ErrPaymentNotFound)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/payments/PAY_999", nil)
	req.Header.Set("Authorization", "Bearer valid-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_ReviewPayment_Success(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "2",
		Role: domain.RoleOperation,
	}
	mockAuthUsecase.On("ValidateToken", "operation-token").Return(user, nil)
	mockPaymentUsecase.On("ReviewPayment", "PAY_001", "2", user).Return(nil)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/payments/PAY_001/review", nil)
	req.Header.Set("Authorization", "Bearer operation-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "payment reviewed successfully", response["message"])

	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_ReviewPayment_Forbidden(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS, // CS role cannot review
	}
	mockAuthUsecase.On("ValidateToken", "cs-token").Return(user, nil)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/payments/PAY_001/review", nil)
	req.Header.Set("Authorization", "Bearer cs-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	mockAuthUsecase.AssertExpectations(t)
}

func TestPaymentHandler_ReviewPayment_PaymentNotFound(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "2",
		Role: domain.RoleOperation,
	}
	mockAuthUsecase.On("ValidateToken", "operation-token").Return(user, nil)
	mockPaymentUsecase.On("ReviewPayment", "PAY_999", "2", user).Return(domain.ErrPaymentNotFound)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/payments/PAY_999/review", nil)
	req.Header.Set("Authorization", "Bearer operation-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_ReviewPayment_AlreadyReviewed(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "2",
		Role: domain.RoleOperation,
	}
	mockAuthUsecase.On("ValidateToken", "operation-token").Return(user, nil)
	mockPaymentUsecase.On("ReviewPayment", "PAY_001", "2", user).Return(domain.ErrPaymentAlreadyReviewed)

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/payments/PAY_001/review", nil)
	req.Header.Set("Authorization", "Bearer operation-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "payment already reviewed", response["error"])

	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}

func TestPaymentHandler_ReviewPayment_InternalError(t *testing.T) {
	mockPaymentUsecase := new(MockPaymentUsecase)
	mockAuthUsecase := new(MockAuthUsecase)

	user := &domain.User{
		ID:   "2",
		Role: domain.RoleOperation,
	}
	mockAuthUsecase.On("ValidateToken", "operation-token").Return(user, nil)
	mockPaymentUsecase.On("ReviewPayment", "PAY_001", "2", user).Return(errors.New("internal error"))

	router := setupPaymentTestRouter(mockPaymentUsecase, mockAuthUsecase)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/payments/PAY_001/review", nil)
	req.Header.Set("Authorization", "Bearer operation-token")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockAuthUsecase.AssertExpectations(t)
	mockPaymentUsecase.AssertExpectations(t)
}
