package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUser_ValidateRole(t *testing.T) {
	tests := []struct {
		name     string
		role     UserRole
		expected error
	}{
		{
			name:     "valid CS role",
			role:     RoleCS,
			expected: nil,
		},
		{
			name:     "valid Operation role",
			role:     RoleOperation,
			expected: nil,
		},
		{
			name:     "invalid role",
			role:     UserRole("invalid"),
			expected: ErrInvalidRole,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Role: tt.role}
			err := user.ValidateRole()
			assert.Equal(t, tt.expected, err)
		})
	}
}

func TestUser_CanReviewPayments(t *testing.T) {
	tests := []struct {
		name     string
		role     UserRole
		expected bool
	}{
		{
			name:     "CS user cannot review",
			role:     RoleCS,
			expected: false,
		},
		{
			name:     "Operation user can review",
			role:     RoleOperation,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Role: tt.role}
			canReview := user.CanReviewPayments()
			assert.Equal(t, tt.expected, canReview)
		})
	}
}

func TestAuthRequest_Validation(t *testing.T) {
	validRequest := AuthRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	assert.NotEmpty(t, validRequest.Email)
	assert.NotEmpty(t, validRequest.Password)
	assert.Contains(t, validRequest.Email, "@")
	assert.GreaterOrEqual(t, len(validRequest.Password), 6)
}

func TestUserRole_Constants(t *testing.T) {
	assert.Equal(t, UserRole("cs"), RoleCS)
	assert.Equal(t, UserRole("operation"), RoleOperation)
}

func TestUser_CreatedAndUpdatedFields(t *testing.T) {
	now := time.Now()
	user := &User{
		ID:        "1",
		Email:     "test@example.com",
		Role:      RoleCS,
		CreatedAt: now,
		UpdatedAt: now,
	}

	assert.Equal(t, "1", user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, RoleCS, user.Role)
	assert.Equal(t, now, user.CreatedAt)
	assert.Equal(t, now, user.UpdatedAt)
}
