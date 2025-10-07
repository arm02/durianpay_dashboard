package usecase

import (
	"durianpay-dashboard/internal/domain"
)

type PaymentUsecase struct {
	paymentRepo domain.PaymentRepository
}

func NewPaymentUsecase(paymentRepo domain.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo: paymentRepo,
	}
}

func (uc *PaymentUsecase) GetPayments(filter domain.PaymentFilter) (*domain.PaymentListResponse, error) {
	filter.SetDefaults()

	payments, err := uc.paymentRepo.GetAll(filter)
	if err != nil {
		return nil, err
	}

	summary, err := uc.paymentRepo.GetSummary()
	if err != nil {
		return nil, err
	}

	totalCount, err := uc.paymentRepo.Count(filter)
	if err != nil {
		return nil, err
	}

	return &domain.PaymentListResponse{
		Payments: payments,
		Summary:  summary,
		Page:     filter.Page,
		Limit:    filter.Limit,
		Total:    totalCount,
	}, nil
}

func (uc *PaymentUsecase) GetPaymentByID(id string) (*domain.Payment, error) {
	return uc.paymentRepo.GetByID(id)
}

func (uc *PaymentUsecase) ReviewPayment(paymentID string, userID string, user *domain.User) error {
	if !user.CanReviewPayments() {
		return domain.ErrUnauthorized
	}

	payment, err := uc.paymentRepo.GetByID(paymentID)
	if err != nil {
		return err
	}

	if payment.IsReviewed {
		return domain.ErrPaymentAlreadyReviewed
	}

	payment.MarkAsReviewed(userID)
	return uc.paymentRepo.Update(payment)
}
