package infrastructure

import (
	"durianpay-dashboard/internal/domain"
	"fmt"
	"sort"
	"strings"
	"time"
)

type MemoryPaymentRepository struct {
	payments map[string]*domain.Payment
	nextID   int
}

func NewMemoryPaymentRepository() *MemoryPaymentRepository {
	repo := &MemoryPaymentRepository{
		payments: make(map[string]*domain.Payment),
		nextID:   1,
	}

	repo.seedData()
	return repo
}

func (r *MemoryPaymentRepository) seedData() {
	merchants := []string{"Tokopedia", "Shopee", "Bukalapak", "Lazada", "Blibli", "JD.ID", "Zalora", "Orami", "Bhinneka", "Elevenia"}
	statuses := []domain.PaymentStatus{domain.StatusCompleted, domain.StatusProcessing, domain.StatusFailed}
	amounts := []float64{50000, 100000, 250000, 500000, 750000, 1000000, 1500000, 2000000}

	baseTime := time.Now().AddDate(0, 0, -30)

	for i := 0; i < 50; i++ {
		payment := &domain.Payment{
			ID:           fmt.Sprintf("PAY_%04d", i+1),
			MerchantName: merchants[i%len(merchants)],
			Amount:       amounts[i%len(amounts)],
			Currency:     "IDR",
			Status:       statuses[i%len(statuses)],
			IsReviewed:   i%5 == 0, // 20% reviewed
			CreatedAt:    baseTime.Add(time.Duration(i) * time.Hour),
			UpdatedAt:    baseTime.Add(time.Duration(i) * time.Hour),
		}

		if payment.IsReviewed {
			reviewerID := "2" // operation user
			payment.ReviewedBy = &reviewerID
			reviewTime := payment.CreatedAt.Add(time.Hour)
			payment.ReviewedAt = &reviewTime
		}

		r.payments[payment.ID] = payment
	}
}

func (r *MemoryPaymentRepository) GetAll(filter domain.PaymentFilter) ([]domain.Payment, error) {
	var payments []domain.Payment

	for _, payment := range r.payments {
		if filter.Status != nil && payment.Status != *filter.Status {
			continue
		}

		if filter.PaymentID != nil && (!strings.Contains(strings.ToLower(payment.ID), strings.ToLower(*filter.PaymentID)) && !strings.Contains(strings.ToLower(payment.MerchantName), strings.ToLower(*filter.PaymentID))) {
			continue
		}

		payments = append(payments, *payment)
	}

	sort.Slice(payments, func(i, j int) bool {
		switch filter.SortBy {
		case "amount":
			if filter.SortOrder == "asc" {
				return payments[i].Amount < payments[j].Amount
			}
			return payments[i].Amount > payments[j].Amount
		case "created_at":
			if filter.SortOrder == "asc" {
				return payments[i].CreatedAt.Before(payments[j].CreatedAt)
			}
			return payments[i].CreatedAt.After(payments[j].CreatedAt)
		default:
			return payments[i].CreatedAt.After(payments[j].CreatedAt)
		}
	})

	start := (filter.Page - 1) * filter.Limit
	end := start + filter.Limit

	if start >= len(payments) {
		return []domain.Payment{}, nil
	}

	if end > len(payments) {
		end = len(payments)
	}

	return payments[start:end], nil
}

func (r *MemoryPaymentRepository) GetByID(id string) (*domain.Payment, error) {
	payment, exists := r.payments[id]
	if !exists {
		return nil, domain.ErrPaymentNotFound
	}
	return payment, nil
}

func (r *MemoryPaymentRepository) Update(payment *domain.Payment) error {
	if _, exists := r.payments[payment.ID]; !exists {
		return domain.ErrPaymentNotFound
	}

	r.payments[payment.ID] = payment
	return nil
}

func (r *MemoryPaymentRepository) GetSummary() (domain.PaymentSummary, error) {
	summary := domain.PaymentSummary{}

	for _, payment := range r.payments {
		summary.Total++
		switch payment.Status {
		case domain.StatusCompleted:
			summary.Completed++
		case domain.StatusProcessing:
			summary.Processing++
		case domain.StatusFailed:
			summary.Failed++
		}
	}

	return summary, nil
}

func (r *MemoryPaymentRepository) Count(filter domain.PaymentFilter) (int, error) {
	count := 0

	for _, payment := range r.payments {
		if filter.Status != nil && payment.Status != *filter.Status {
			continue
		}

		if filter.PaymentID != nil && !strings.Contains(strings.ToLower(payment.ID), strings.ToLower(*filter.PaymentID)) {
			continue
		}

		count++
	}

	return count, nil
}
