package infrastructure

import (
	"durianpay-dashboard/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestNewMemoryUserRepository(t *testing.T) {
	repo := NewMemoryUserRepository()

	assert.NotNil(t, repo)
	assert.NotNil(t, repo.users)
	assert.Len(t, repo.users, 2)
}

func TestMemoryUserRepository_GetByEmail_Success(t *testing.T) {
	repo := NewMemoryUserRepository()

	csUser, err := repo.GetByEmail("cs@durianpay.com")
	assert.NoError(t, err)
	assert.NotNil(t, csUser)
	assert.Equal(t, "cs@durianpay.com", csUser.Email)
	assert.Equal(t, domain.RoleCS, csUser.Role)

	opUser, err := repo.GetByEmail("operation@durianpay.com")
	assert.NoError(t, err)
	assert.NotNil(t, opUser)
	assert.Equal(t, "operation@durianpay.com", opUser.Email)
	assert.Equal(t, domain.RoleOperation, opUser.Role)
}

func TestMemoryUserRepository_GetByEmail_NotFound(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByEmail("nonexistent@example.com")
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "user not found")
}

func TestMemoryUserRepository_GetByID_Success(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByID("1")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, "cs@durianpay.com", user.Email)

	user, err = repo.GetByID("2")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "2", user.ID)
	assert.Equal(t, "operation@durianpay.com", user.Email)
}

func TestMemoryUserRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByID("999")
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "user not found")
}

func TestMemoryUserRepository_PasswordsAreHashed(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByEmail("cs@durianpay.com")
	assert.NoError(t, err)
	assert.NotEqual(t, "password123", user.Password)

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("password123"))
	assert.NoError(t, err)
}

func TestMemoryUserRepository_SeedData(t *testing.T) {
	repo := NewMemoryUserRepository()

	csUser, err := repo.GetByEmail("cs@durianpay.com")
	assert.NoError(t, err)
	assert.Equal(t, domain.RoleCS, csUser.Role)
	assert.Equal(t, "1", csUser.ID)

	opUser, err := repo.GetByEmail("operation@durianpay.com")
	assert.NoError(t, err)
	assert.Equal(t, domain.RoleOperation, opUser.Role)
	assert.Equal(t, "2", opUser.ID)

	assert.False(t, csUser.CreatedAt.IsZero())
	assert.False(t, csUser.UpdatedAt.IsZero())
	assert.False(t, opUser.CreatedAt.IsZero())
	assert.False(t, opUser.UpdatedAt.IsZero())

	err = bcrypt.CompareHashAndPassword([]byte(csUser.Password), []byte("password123"))
	assert.NoError(t, err)
	err = bcrypt.CompareHashAndPassword([]byte(opUser.Password), []byte("password123"))
	assert.NoError(t, err)

	assert.Equal(t, 2, len(repo.users))
	_, exists := repo.users["cs@durianpay.com"]
	assert.True(t, exists)
	_, exists = repo.users["operation@durianpay.com"]
	assert.True(t, exists)
}

func TestMemoryUserRepository_GetByEmail_CaseSensitive(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByEmail("CS@DURIANPAY.COM")
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "user not found")
}

func TestMemoryUserRepository_GetByID_EmptyString(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByID("")
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "user not found")
}

func TestMemoryUserRepository_EdgeCases(t *testing.T) {
	repo := NewMemoryUserRepository()

	user, err := repo.GetByID("@#$%")
	assert.Error(t, err)
	assert.Nil(t, user)

	longID := string(make([]byte, 1000))
	for i := range longID {
		longID = longID[:i] + "x" + longID[i+1:]
	}
	user, err = repo.GetByID(longID)
	assert.Error(t, err)
	assert.Nil(t, user)
}
