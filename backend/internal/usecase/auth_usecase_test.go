package usecase

import (
	"durianpay-dashboard/internal/domain"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByID(id string) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func TestAuthUsecase_Login_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		ID:       "1",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(user, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "password123",
	}

	result, err := authUsecase.Login(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.Token)
	assert.Equal(t, domain.RoleCS, result.Role)
	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_Login_InvalidCredentials(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		ID:       "1",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(user, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "wrongpassword",
	}

	result, err := authUsecase.Login(req)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrInvalidCredentials, err)
	assert.Nil(t, result)
	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_Login_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	mockRepo.On("GetByEmail", "nonexistent@durianpay.com").Return(nil, domain.ErrInvalidCredentials)

	req := &domain.AuthRequest{
		Email:    "nonexistent@durianpay.com",
		Password: "password123",
	}

	result, err := authUsecase.Login(req)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrInvalidCredentials, err)
	assert.Nil(t, result)
	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_ValidateToken_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	user := &domain.User{
		ID:   "1",
		Role: domain.RoleCS,
	}

	mockRepo.On("GetByID", "1").Return(user, nil)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	loginUser := &domain.User{
		ID:       "1",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(loginUser, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "password123",
	}

	response, err := authUsecase.Login(req)
	assert.NoError(t, err)

	validatedUser, err := authUsecase.ValidateToken(response.Token)

	assert.NoError(t, err)
	assert.NotNil(t, validatedUser)
	assert.Equal(t, "1", validatedUser.ID)
	assert.Equal(t, domain.RoleCS, validatedUser.Role)

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_ValidateToken_InvalidToken(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	user, err := authUsecase.ValidateToken("invalid-token")

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, domain.ErrUnauthorized, err)
}

func TestAuthUsecase_ValidateToken_UserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	loginUser := &domain.User{
		ID:       "999",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(loginUser, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "password123",
	}

	response, err := authUsecase.Login(req)
	assert.NoError(t, err)

	mockRepo.On("GetByID", "999").Return(nil, domain.ErrInvalidCredentials)

	user, err := authUsecase.ValidateToken(response.Token)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, domain.ErrUnauthorized, err)

	mockRepo.AssertExpectations(t)
}

func TestNewAuthUsecase(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtSecret := "test-secret"
	tokenExpiry := time.Hour

	authUsecase := NewAuthUsecase(mockRepo, jwtSecret, tokenExpiry)

	assert.NotNil(t, authUsecase)
}

func TestAuthUsecase_Login_EmptyCredentials(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Hour)

	req := &domain.AuthRequest{
		Email:    "",
		Password: "password123",
	}

	response, err := authUsecase.Login(req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, domain.ErrInvalidCredentials, err)

	req = &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "",
	}

	response, err = authUsecase.Login(req)
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, domain.ErrInvalidCredentials, err)
}

func TestAuthUsecase_ValidateToken_ExpiredToken(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase := NewAuthUsecase(mockRepo, "test-secret", time.Nanosecond)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		ID:       "1",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(user, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "password123",
	}

	response, err := authUsecase.Login(req)
	assert.NoError(t, err)

	time.Sleep(time.Microsecond * 10)

	validatedUser, err := authUsecase.ValidateToken(response.Token)

	assert.Error(t, err)
	assert.Nil(t, validatedUser)
	assert.Equal(t, domain.ErrUnauthorized, err)

	mockRepo.AssertExpectations(t)
}

func TestAuthUsecase_ValidateToken_DifferentSecret(t *testing.T) {
	mockRepo := new(MockUserRepository)
	authUsecase1 := NewAuthUsecase(mockRepo, "secret1", time.Hour)
	authUsecase2 := NewAuthUsecase(mockRepo, "secret2", time.Hour)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		ID:       "1",
		Email:    "test@durianpay.com",
		Password: string(hashedPassword),
		Role:     domain.RoleCS,
	}

	mockRepo.On("GetByEmail", "test@durianpay.com").Return(user, nil)

	req := &domain.AuthRequest{
		Email:    "test@durianpay.com",
		Password: "password123",
	}

	response, err := authUsecase1.Login(req)
	assert.NoError(t, err)

	validatedUser, err := authUsecase2.ValidateToken(response.Token)

	assert.Error(t, err)
	assert.Nil(t, validatedUser)
	assert.Equal(t, domain.ErrUnauthorized, err)

	mockRepo.AssertExpectations(t)
}
