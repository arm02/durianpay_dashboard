package domain

import (
	"errors"
	"time"
)

type UserRole string

const (
	RoleCS        UserRole = "cs"
	RoleOperation UserRole = "operation"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("unauthorized access")
	ErrInvalidRole        = errors.New("invalid user role")
)

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      UserRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) ValidateRole() error {
	if u.Role != RoleCS && u.Role != RoleOperation {
		return ErrInvalidRole
	}
	return nil
}

func (u *User) CanReviewPayments() bool {
	return u.Role == RoleOperation
}

type AuthRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthResponse struct {
	Token string   `json:"token"`
	Role  UserRole `json:"role"`
}

type UserRepository interface {
	GetByEmail(email string) (*User, error)
	GetByID(id string) (*User, error)
}
