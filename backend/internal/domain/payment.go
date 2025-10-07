package domain

import (
	"errors"
	"time"
)

type PaymentStatus string

const (
	StatusCompleted  PaymentStatus = "completed"
	StatusProcessing PaymentStatus = "processing"
	StatusFailed     PaymentStatus = "failed"
)

var (
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrInvalidStatus          = errors.New("invalid payment status")
	ErrPaymentAlreadyReviewed = errors.New("payment already reviewed")
)

type Payment struct {
	ID           string        `json:"id"`
	MerchantName string        `json:"merchant_name"`
	Amount       float64       `json:"amount"`
	Currency     string        `json:"currency"`
	Status       PaymentStatus `json:"status"`
	IsReviewed   bool          `json:"is_reviewed"`
	ReviewedBy   *string       `json:"reviewed_by,omitempty"`
	ReviewedAt   *time.Time    `json:"reviewed_at,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

func (p *Payment) ValidateStatus() error {
	if p.Status != StatusCompleted && p.Status != StatusProcessing && p.Status != StatusFailed {
		return ErrInvalidStatus
	}
	return nil
}

func (p *Payment) MarkAsReviewed(reviewerID string) {
	p.IsReviewed = true
	p.ReviewedBy = &reviewerID
	now := time.Now()
	p.ReviewedAt = &now
	p.UpdatedAt = now
}

type PaymentFilter struct {
	Status    *PaymentStatus `json:"status,omitempty"`
	PaymentID *string        `json:"payment_id,omitempty"`
	Page      int            `json:"page"`
	Limit     int            `json:"limit"`
	SortBy    string         `json:"sort_by"`
	SortOrder string         `json:"sort_order"`
}

func (f *PaymentFilter) SetDefaults() {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 10
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.SortOrder == "" {
		f.SortOrder = "desc"
	}
}

type PaymentSummary struct {
	Total      int `json:"total"`
	Completed  int `json:"completed"`
	Processing int `json:"processing"`
	Failed     int `json:"failed"`
}

type PaymentListResponse struct {
	Payments []Payment      `json:"payments"`
	Summary  PaymentSummary `json:"summary"`
	Page     int            `json:"page"`
	Limit    int            `json:"limit"`
	Total    int            `json:"total_count"`
}

type PaymentRepository interface {
	GetAll(filter PaymentFilter) ([]Payment, error)
	GetByID(id string) (*Payment, error)
	Update(payment *Payment) error
	GetSummary() (PaymentSummary, error)
	Count(filter PaymentFilter) (int, error)
}
