package http

import "durianpay-dashboard/internal/domain"

type AuthUsecaseInterface interface {
	Login(req *domain.AuthRequest) (*domain.AuthResponse, error)
	ValidateToken(tokenString string) (*domain.User, error)
}

type PaymentUsecaseInterface interface {
	GetPayments(filter domain.PaymentFilter) (*domain.PaymentListResponse, error)
	GetPaymentByID(id string) (*domain.Payment, error)
	ReviewPayment(paymentID string, userID string, user *domain.User) error
}
