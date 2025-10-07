package infrastructure

import (
	"durianpay-dashboard/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMemoryPaymentRepository(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	assert.NotNil(t, repo)
	assert.NotNil(t, repo.payments)
	assert.Equal(t, 50, len(repo.payments))
}

func TestMemoryPaymentRepository_GetAll_NoFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:  1,
		Limit: 10,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.Len(t, payments, 10)

	if len(payments) > 1 {
		assert.True(t, payments[0].CreatedAt.After(payments[1].CreatedAt) ||
			payments[0].CreatedAt.Equal(payments[1].CreatedAt))
	}
}

func TestMemoryPaymentRepository_GetAll_WithStatusFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	completedStatus := domain.StatusCompleted
	filter := domain.PaymentFilter{
		Status: &completedStatus,
		Page:   1,
		Limit:  50,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)

	for _, payment := range payments {
		assert.Equal(t, domain.StatusCompleted, payment.Status)
	}
}

func TestMemoryPaymentRepository_GetAll_WithPaymentIDFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	searchID := "PAY_0001"
	filter := domain.PaymentFilter{
		PaymentID: &searchID,
		Page:      1,
		Limit:     50,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)

	found := false
	for _, payment := range payments {
		if payment.ID == "PAY_0001" {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestMemoryPaymentRepository_GetAll_Pagination(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter1 := domain.PaymentFilter{
		Page:  1,
		Limit: 5,
	}
	filter1.SetDefaults()

	payments1, err := repo.GetAll(filter1)
	assert.NoError(t, err)
	assert.Len(t, payments1, 5)

	filter2 := domain.PaymentFilter{
		Page:  2,
		Limit: 5,
	}
	filter2.SetDefaults()

	payments2, err := repo.GetAll(filter2)
	assert.NoError(t, err)
	assert.Len(t, payments2, 5)

	assert.NotEqual(t, payments1[0].ID, payments2[0].ID)
}

func TestMemoryPaymentRepository_GetAll_Sorting(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:      1,
		Limit:     10,
		SortBy:    "amount",
		SortOrder: "asc",
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.True(t, len(payments) > 1)

	for i := 0; i < len(payments)-1; i++ {
		assert.True(t, payments[i].Amount <= payments[i+1].Amount)
	}
}

func TestMemoryPaymentRepository_GetAll_Sorting_AmountDesc(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:      1,
		Limit:     10,
		SortBy:    "amount",
		SortOrder: "desc",
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.True(t, len(payments) > 1)

	for i := 0; i < len(payments)-1; i++ {
		assert.True(t, payments[i].Amount >= payments[i+1].Amount)
	}
}

func TestMemoryPaymentRepository_GetAll_Sorting_CreatedAtAsc(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:      1,
		Limit:     10,
		SortBy:    "created_at",
		SortOrder: "asc",
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.True(t, len(payments) > 1)

	for i := 0; i < len(payments)-1; i++ {
		assert.True(t, payments[i].CreatedAt.Before(payments[i+1].CreatedAt) ||
			payments[i].CreatedAt.Equal(payments[i+1].CreatedAt))
	}
}

func TestMemoryPaymentRepository_GetAll_Sorting_DefaultCase(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:      1,
		Limit:     10,
		SortBy:    "invalid_field",
		SortOrder: "desc",
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.True(t, len(payments) > 1)

	for i := 0; i < len(payments)-1; i++ {
		assert.True(t, payments[i].CreatedAt.After(payments[i+1].CreatedAt) ||
			payments[i].CreatedAt.Equal(payments[i+1].CreatedAt))
	}
}

func TestMemoryPaymentRepository_GetAll_EmptyResult_PageBeyondRange(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:  100,
		Limit: 10,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.Len(t, payments, 0)
}

func TestMemoryPaymentRepository_GetAll_PartialLastPage(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{
		Page:  9,
		Limit: 6,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	assert.True(t, len(payments) <= 6)
}

func TestMemoryPaymentRepository_GetAll_CaseInsensitivePaymentIDFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()
	searchID := "pay_0001"
	filter := domain.PaymentFilter{
		PaymentID: &searchID,
		Page:      1,
		Limit:     50,
	}
	filter.SetDefaults()

	payments, err := repo.GetAll(filter)
	assert.NoError(t, err)
	found := false
	for _, payment := range payments {
		if payment.ID == "PAY_0001" {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestMemoryPaymentRepository_GetByID_Success(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	payment, err := repo.GetByID("PAY_0001")
	assert.NoError(t, err)
	assert.NotNil(t, payment)
	assert.Equal(t, "PAY_0001", payment.ID)
}

func TestMemoryPaymentRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	payment, err := repo.GetByID("NONEXISTENT")
	assert.Error(t, err)
	assert.Nil(t, payment)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
}

func TestMemoryPaymentRepository_Update_Success(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	payment, err := repo.GetByID("PAY_0001")
	assert.NoError(t, err)

	if !payment.IsReviewed {
		payment.MarkAsReviewed("reviewer123")
	} else {
		originalReviewer := payment.ReviewedBy
		payment.MarkAsReviewed("new-reviewer123")

		err = repo.Update(payment)
		assert.NoError(t, err)

		updatedPayment, err := repo.GetByID("PAY_0001")
		assert.NoError(t, err)
		assert.NotEqual(t, originalReviewer, updatedPayment.ReviewedBy)
		assert.Equal(t, "new-reviewer123", *updatedPayment.ReviewedBy)
		return
	}

	err = repo.Update(payment)
	assert.NoError(t, err)

	updatedPayment, err := repo.GetByID("PAY_0001")
	assert.NoError(t, err)
	assert.True(t, updatedPayment.IsReviewed)
}

func TestMemoryPaymentRepository_Update_NotFound(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	payment := &domain.Payment{
		ID: "NONEXISTENT",
	}

	err := repo.Update(payment)
	assert.Error(t, err)
	assert.Equal(t, domain.ErrPaymentNotFound, err)
}

func TestMemoryPaymentRepository_GetSummary(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	summary, err := repo.GetSummary()
	assert.NoError(t, err)
	assert.Equal(t, 50, summary.Total)
	assert.True(t, summary.Completed > 0)
	assert.True(t, summary.Processing > 0)
	assert.True(t, summary.Failed > 0)
	assert.Equal(t, summary.Total, summary.Completed+summary.Processing+summary.Failed)
}

func TestMemoryPaymentRepository_Count_NoFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	filter := domain.PaymentFilter{}
	filter.SetDefaults()

	count, err := repo.Count(filter)
	assert.NoError(t, err)
	assert.Equal(t, 50, count)
}

func TestMemoryPaymentRepository_Count_WithFilter(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	completedStatus := domain.StatusCompleted
	filter := domain.PaymentFilter{
		Status: &completedStatus,
	}
	filter.SetDefaults()

	count, err := repo.Count(filter)
	assert.NoError(t, err)
	assert.True(t, count > 0 && count < 50)
}

func TestMemoryPaymentRepository_SeedData(t *testing.T) {
	repo := NewMemoryPaymentRepository()

	assert.Equal(t, 50, len(repo.payments))
	reviewedCount := 0
	for _, payment := range repo.payments {
		if payment.IsReviewed {
			reviewedCount++
			assert.NotNil(t, payment.ReviewedBy)
			assert.NotNil(t, payment.ReviewedAt)
		}
	}
	assert.True(t, reviewedCount > 0)

	for _, payment := range repo.payments {
		assert.NotEmpty(t, payment.ID)
		assert.NotEmpty(t, payment.MerchantName)
		assert.True(t, payment.Amount > 0)
		assert.Equal(t, "IDR", payment.Currency)
		assert.Contains(t, []domain.PaymentStatus{
			domain.StatusCompleted,
			domain.StatusProcessing,
			domain.StatusFailed,
		}, payment.Status)
		assert.False(t, payment.CreatedAt.IsZero())
		assert.False(t, payment.UpdatedAt.IsZero())
	}
}
