package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPayment_ValidateStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   PaymentStatus
		expected error
	}{
		{
			name:     "valid completed status",
			status:   StatusCompleted,
			expected: nil,
		},
		{
			name:     "valid processing status",
			status:   StatusProcessing,
			expected: nil,
		},
		{
			name:     "valid failed status",
			status:   StatusFailed,
			expected: nil,
		},
		{
			name:     "invalid status",
			status:   PaymentStatus("invalid"),
			expected: ErrInvalidStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payment := &Payment{Status: tt.status}
			err := payment.ValidateStatus()
			assert.Equal(t, tt.expected, err)
		})
	}
}

func TestPayment_MarkAsReviewed(t *testing.T) {
	payment := &Payment{
		ID:         "PAY_001",
		IsReviewed: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	reviewerID := "reviewer123"
	beforeReview := time.Now()

	payment.MarkAsReviewed(reviewerID)

	assert.True(t, payment.IsReviewed)
	assert.NotNil(t, payment.ReviewedBy)
	assert.Equal(t, reviewerID, *payment.ReviewedBy)
	assert.NotNil(t, payment.ReviewedAt)
	assert.True(t, payment.ReviewedAt.After(beforeReview) || payment.ReviewedAt.Equal(beforeReview))
	assert.True(t, payment.UpdatedAt.After(beforeReview) || payment.UpdatedAt.Equal(beforeReview))
}

func TestPaymentFilter_SetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		filter   PaymentFilter
		expected PaymentFilter
	}{
		{
			name:   "empty filter",
			filter: PaymentFilter{},
			expected: PaymentFilter{
				Page:      1,
				Limit:     10,
				SortBy:    "created_at",
				SortOrder: "desc",
			},
		},
		{
			name: "filter with page 0",
			filter: PaymentFilter{
				Page: 0,
			},
			expected: PaymentFilter{
				Page:      1,
				Limit:     10,
				SortBy:    "created_at",
				SortOrder: "desc",
			},
		},
		{
			name: "filter with limit over 100",
			filter: PaymentFilter{
				Limit: 150,
			},
			expected: PaymentFilter{
				Page:      1,
				Limit:     10,
				SortBy:    "created_at",
				SortOrder: "desc",
			},
		},
		{
			name: "filter with custom values",
			filter: PaymentFilter{
				Page:      2,
				Limit:     25,
				SortBy:    "amount",
				SortOrder: "asc",
			},
			expected: PaymentFilter{
				Page:      2,
				Limit:     25,
				SortBy:    "amount",
				SortOrder: "asc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.SetDefaults()
			assert.Equal(t, tt.expected.Page, tt.filter.Page)
			assert.Equal(t, tt.expected.Limit, tt.filter.Limit)
			assert.Equal(t, tt.expected.SortBy, tt.filter.SortBy)
			assert.Equal(t, tt.expected.SortOrder, tt.filter.SortOrder)
		})
	}
}

func TestPaymentStatus_Constants(t *testing.T) {
	assert.Equal(t, PaymentStatus("completed"), StatusCompleted)
	assert.Equal(t, PaymentStatus("processing"), StatusProcessing)
	assert.Equal(t, PaymentStatus("failed"), StatusFailed)
}

func TestPaymentSummary_Structure(t *testing.T) {
	summary := PaymentSummary{
		Total:      100,
		Completed:  70,
		Processing: 20,
		Failed:     10,
	}

	assert.Equal(t, 100, summary.Total)
	assert.Equal(t, 70, summary.Completed)
	assert.Equal(t, 20, summary.Processing)
	assert.Equal(t, 10, summary.Failed)
}

func TestPaymentListResponse_Structure(t *testing.T) {
	payments := []Payment{
		{ID: "PAY_001", Status: StatusCompleted},
		{ID: "PAY_002", Status: StatusProcessing},
	}

	summary := PaymentSummary{
		Total:      2,
		Completed:  1,
		Processing: 1,
		Failed:     0,
	}

	response := PaymentListResponse{
		Payments: payments,
		Summary:  summary,
		Page:     1,
		Limit:    10,
		Total:    2,
	}

	assert.Len(t, response.Payments, 2)
	assert.Equal(t, summary, response.Summary)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	assert.Equal(t, 2, response.Total)
}
