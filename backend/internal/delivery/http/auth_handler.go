package http

import (
	"durianpay-dashboard/internal/domain"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authUsecase AuthUsecaseInterface
}

func NewAuthHandler(authUsecase AuthUsecaseInterface) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
	}
}

// Login godoc
// @Summary      Authenticate user and get JWT token
// @Description  Login with email and password to receive JWT token and user role
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        credentials  body      domain.AuthRequest  true  "User credentials"
// @Success      200          {object}  domain.AuthResponse
// @Failure      400          {object}  map[string]interface{}
// @Failure      401          {object}  map[string]interface{}
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"message": err.Error(),
		})
		return
	}

	resp, err := h.authUsecase.Login(&req)
	if err != nil {
		if err == domain.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "authentication failed",
				"message": "invalid email or password",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal server error",
			"message": "failed to authenticate user",
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "missing authorization header",
			})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		user, err := h.authUsecase.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid or expired token",
			})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func (h *AuthHandler) RequireOperationRole() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "user context not found",
			})
			c.Abort()
			return
		}

		u, ok := user.(*domain.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal server error",
				"message": "invalid user context",
			})
			c.Abort()
			return
		}

		if !u.CanReviewPayments() {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
