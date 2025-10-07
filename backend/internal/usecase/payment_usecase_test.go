package usecase

import (
	"durianpay-dashboard/internal/domain"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPaymentRepository struct {
	mock.Mock
}

func (m *MockPaymentRepository) GetAll(filter domain.PaymentFilter) ([]domain.Payment, error) {
	args := m.Called(filter)
	return args.Get(0).([]domain.Payment), args.Error(1)
}

func (m *MockPaymentRepository) GetByID(id string) (*domain.Payment, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Payment), args.Error(1)
}

func (m *MockPaymentRepository) Update(payment *domain.Payment) error {
	args := m.Called(payment)
	return args.Error(0)
}

func (m *MockPaymentRepository) GetSummary() (domain.PaymentSummary, error) {
	args := m.Called()
	return args.Get(0).(domain.PaymentSummary), args.Error(1)
}

func (m *MockPaymentRepository) Count(filter domain.PaymentFilter) (int, error) {
	args := m.Called(filter)
	return args.Int(0), args.Error(1)
}

func TestPaymentUsecase_GetPayments_Success(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	payments := []domain.Payment{
		{
			ID:           "PAY_001",
			MerchantName: "Test Merchant",
			Amount:       100000,
			Status:       domain.StatusCompleted,
			CreatedAt:    time.Now(),
		},
	}

	summary := domain.PaymentSummary{
		Total:     1,
		Completed: 1,
	}

	mockRepo.On("GetAll", filter).Return(payments, nil)
	mockRepo.On("GetSummary").Return(summary, nil)
	mockRepo.On("Count", filter).Return(1, nil)

	result, err := paymentUsecase.GetPayments(filter)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Payments, 1)
	assert.Equal(t, "PAY_001", result.Payments[0].ID)
	assert.Equal(t, 1, result.Summary.Total)
	assert.Equal(t, 1, result.Total)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_ReviewPayment_Success(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	payment := &domain.Payment{
		ID:         "PAY_001",
		Status:     domain.StatusCompleted,
		IsReviewed: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleOperation,
	}

	mockRepo.On("GetByID", "PAY_001").Return(payment, nil)
	mockRepo.On("Update", mock.AnythingOfType("*domain.Payment")).Return(nil)

	err := paymentUsecase.ReviewPayment("PAY_001", "1", user)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_ReviewPayment_Unauthorized(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}

	err := paymentUsecase.ReviewPayment("PAY_001", "1", user)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrUnauthorized, err)
}

func TestPaymentUsecase_ReviewPayment_NotFound(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleOperation,
	}

	mockRepo.On("GetByID", "PAY_999").Return(nil, domain.ErrPaymentNotFound)

	err := paymentUsecase.ReviewPayment("PAY_999", "1", user)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_ReviewPayment_AlreadyReviewed(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	payment := &domain.Payment{
		ID:         "PAY_001",
		Status:     domain.StatusCompleted,
		IsReviewed: true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleOperation,
	}

	mockRepo.On("GetByID", "PAY_001").Return(payment, nil)

	err := paymentUsecase.ReviewPayment("PAY_001", "1", user)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrPaymentAlreadyReviewed, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPaymentByID_Success(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	payment := &domain.Payment{
		ID:           "PAY_001",
		MerchantName: "Test Merchant",
		Amount:       100000,
		Status:       domain.StatusCompleted,
		CreatedAt:    time.Now(),
	}

	mockRepo.On("GetByID", "PAY_001").Return(payment, nil)

	result, err := paymentUsecase.GetPaymentByID("PAY_001")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "PAY_001", result.ID)
	assert.Equal(t, "Test Merchant", result.MerchantName)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPaymentByID_NotFound(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	mockRepo.On("GetByID", "PAY_999").Return(nil, domain.ErrPaymentNotFound)

	result, err := paymentUsecase.GetPaymentByID("PAY_999")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPayments_WithFilters(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	completedStatus := domain.StatusCompleted
	filter := domain.PaymentFilter{
		Status: &completedStatus,
		Page:   1,
		Limit:  10,
	}
	filter.SetDefaults()

	payments := []domain.Payment{
		{
			ID:           "PAY_001",
			MerchantName: "Test Merchant",
			Amount:       100000,
			Status:       domain.StatusCompleted,
			CreatedAt:    time.Now(),
		},
	}

	summary := domain.PaymentSummary{
		Total:     1,
		Completed: 1,
	}

	mockRepo.On("GetAll", filter).Return(payments, nil)
	mockRepo.On("GetSummary").Return(summary, nil)
	mockRepo.On("Count", filter).Return(1, nil)

	result, err := paymentUsecase.GetPayments(filter)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Payments, 1)
	assert.Equal(t, domain.StatusCompleted, result.Payments[0].Status)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPayments_EmptyResult(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	payments := []domain.Payment{}
	summary := domain.PaymentSummary{
		Total:      0,
		Completed:  0,
		Processing: 0,
		Failed:     0,
	}

	mockRepo.On("GetAll", filter).Return(payments, nil)
	mockRepo.On("GetSummary").Return(summary, nil)
	mockRepo.On("Count", filter).Return(0, nil)

	result, err := paymentUsecase.GetPayments(filter)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Payments, 0)
	assert.Equal(t, 0, result.Summary.Total)
	mockRepo.AssertExpectations(t)
}

func TestNewPaymentUsecase(t *testing.T) {
	mockRepo := new(MockPaymentRepository)

	paymentUsecase := NewPaymentUsecase(mockRepo)

	assert.NotNil(t, paymentUsecase)
	assert.Equal(t, mockRepo, paymentUsecase.paymentRepo)
}

func TestPaymentUsecase_GetPayments_GetAllError(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	mockRepo.On("GetAll", filter).Return([]domain.Payment{}, domain.ErrPaymentNotFound)

	result, err := paymentUsecase.GetPayments(filter)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPayments_GetSummaryError(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	payments := []domain.Payment{
		{
			ID:           "PAY_001",
			MerchantName: "Test Merchant",
			Amount:       100000,
			Status:       domain.StatusCompleted,
			CreatedAt:    time.Now(),
		},
	}

	mockRepo.On("GetAll", filter).Return(payments, nil)
	mockRepo.On("GetSummary").Return(domain.PaymentSummary{}, domain.ErrPaymentNotFound)

	result, err := paymentUsecase.GetPayments(filter)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_GetPayments_CountError(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	payments := []domain.Payment{
		{
			ID:           "PAY_001",
			MerchantName: "Test Merchant",
			Amount:       100000,
			Status:       domain.StatusCompleted,
			CreatedAt:    time.Now(),
		},
	}

	summary := domain.PaymentSummary{
		Total:     1,
		Completed: 1,
	}

	mockRepo.On("GetAll", filter).Return(payments, nil)
	mockRepo.On("GetSummary").Return(summary, nil)
	mockRepo.On("Count", filter).Return(0, domain.ErrPaymentNotFound)

	result, err := paymentUsecase.GetPayments(filter)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}

func TestPaymentUsecase_ReviewPayment_UpdateError(t *testing.T) {
	mockRepo := new(MockPaymentRepository)
	paymentUsecase := NewPaymentUsecase(mockRepo)

	payment := &domain.Payment{
		ID:         "PAY_001",
		Status:     domain.StatusCompleted,
		IsReviewed: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleOperation,
	}

	mockRepo.On("GetByID", "PAY_001").Return(payment, nil)
	mockRepo.On("Update", mock.AnythingOfType("*domain.Payment")).Return(domain.ErrPaymentNotFound)

	err := paymentUsecase.ReviewPayment("PAY_001", "1", user)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
	mockRepo.AssertExpectations(t)
}
