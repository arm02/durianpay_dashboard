package http

import (
	"durianpay-dashboard/internal/domain"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentUsecase   PaymentUsecaseInterface
	idempotencyStore sync.Map
}

func NewPaymentHandler(paymentUsecase PaymentUsecaseInterface) *PaymentHandler {
	return &PaymentHandler{
		paymentUsecase:   paymentUsecase,
		idempotencyStore: sync.Map{},
	}
}

// GetPayments godoc
// @Summary      Get paginated list of payments
// @Description  Retrieve payments with optional filtering, sorting, and pagination
// @Tags         Payments
// @Produce      json
// @Param        status       query     string  false  "Filter by payment status" Enums(completed, processing, failed)
// @Param        payment_id   query     string  false  "Search by payment ID (partial match)"
// @Param        page         query     int     false  "Page number for pagination (default: 1)" minimum(1)
// @Param        limit        query     int     false  "Number of items per page (default: 10, max: 100)" minimum(1) maximum(100)
// @Param        sort_by      query     string  false  "Sort field (default: created_at)" Enums(created_at, amount)
// @Param        sort_order   query     string  false  "Sort order (default: desc)" Enums(asc, desc)
// @Success      200          {object}  domain.PaymentListResponse
// @Failure      400          {object}  map[string]interface{}
// @Failure      401          {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /payments [get]
func (h *PaymentHandler) GetPayments(c *gin.Context) {
	filter := domain.PaymentFilter{}

	if status := c.Query("status"); status != "" {
		paymentStatus := domain.PaymentStatus(status)
		if err := (&domain.Payment{Status: paymentStatus}).ValidateStatus(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid status",
				"message": "status must be one of: completed, processing, failed",
			})
			return
		}
		filter.Status = &paymentStatus
	}

	if paymentID := c.Query("payment_id"); paymentID != "" {
		filter.PaymentID = &paymentID
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			filter.Page = page
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = limit
		}
	}

	if sortBy := c.Query("sort_by"); sortBy != "" {
		filter.SortBy = sortBy
	}

	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		filter.SortOrder = sortOrder
	}

	response, err := h.paymentUsecase.GetPayments(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal server error",
			"message": "failed to fetch payments",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetPaymentByID godoc
// @Summary      Get payment by ID
// @Description  Retrieve a single payment by its ID
// @Tags         Payments
// @Produce      json
// @Param        id   path      string  true  "Payment ID"
// @Success      200  {object}  domain.Payment
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /payments/{id} [get]
func (h *PaymentHandler) GetPaymentByID(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"message": "payment id is required",
		})
		return
	}

	payment, err := h.paymentUsecase.GetPaymentByID(paymentID)
	if err != nil {
		if err == domain.ErrPaymentNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "payment not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get payment",
		})
		return
	}

	c.JSON(http.StatusOK, payment)
}

// ReviewPayment godoc
// @Summary      Mark payment as reviewed
// @Description  Mark a payment as reviewed (operation role only)
// @Tags         Payments
// @Produce      json
// @Param        id   path      string  true  "Payment ID to review"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /payment/{id}/review [put]
func (h *PaymentHandler) ReviewPayment(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"message": "payment id is required",
		})
		return
	}

	idempotencyKey := c.GetHeader("Idempotency-Key")
	if idempotencyKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"message": "missing idempotency key",
		})
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "user context not found",
		})
		return
	}

	u, ok := user.(*domain.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal server error",
			"message": "invalid user context",
		})
		return
	}
	memKey := fmt.Sprintf("%s:%s", u.ID, idempotencyKey)
	if _, exist := h.idempotencyStore.Load(memKey); exist {
		c.JSON(http.StatusOK, gin.H{
			"message": "payment already reviewed",
			"success": true,
		})
		return
	}
	err := h.paymentUsecase.ReviewPayment(paymentID, u.ID, u)
	if err != nil {
		if err == domain.ErrPaymentNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "payment not found",
				"message": "the specified payment does not exist",
			})
			return
		}

		if err == domain.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions to review payments",
			})
			return
		}

		if err == domain.ErrPaymentAlreadyReviewed {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "payment already reviewed",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal server error",
			"message": "failed to review payment",
		})
		return
	}

	h.idempotencyStore.Store(memKey, time.Now())

	c.JSON(http.StatusOK, gin.H{
		"message": "payment reviewed successfully",
		"success": true,
	})
}

func (h *PaymentHandler) StartIdempotencyKeyCleaner() {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		for range ticker.C {
			now := time.Now()
			h.idempotencyStore.Range(func(key, value interface{}) bool {
				if t, ok := value.(time.Time); ok {
					if now.Sub(t) > 10*time.Minute {
						h.idempotencyStore.Delete(key)
					}
				}
				return true
			})
		}
	}()
}
