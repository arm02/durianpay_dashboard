package infrastructure

import (
	"durianpay-dashboard/internal/domain"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type MemoryUserRepository struct {
	users map[string]*domain.User
}

func NewMemoryUserRepository() *MemoryUserRepository {
	repo := &MemoryUserRepository{
		users: make(map[string]*domain.User),
	}

	repo.seedData()
	return repo
}

func (r *MemoryUserRepository) seedData() {
	csPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	opPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	users := []*domain.User{
		{
			ID:        "1",
			Email:     "cs@durianpay.com",
			Password:  string(csPassword),
			Role:      domain.RoleCS,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "2",
			Email:     "operation@durianpay.com",
			Password:  string(opPassword),
			Role:      domain.RoleOperation,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, user := range users {
		r.users[user.Email] = user
	}
}

func (r *MemoryUserRepository) GetByEmail(email string) (*domain.User, error) {
	user, exists := r.users[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (r *MemoryUserRepository) GetByID(id string) (*domain.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}
