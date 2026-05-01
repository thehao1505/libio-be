package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/delivery/http/response"
	authusecase "github.com/libio/internal/usecase/auth"
)

type AuthHandler struct {
	uc *authusecase.Usecase
}

func NewAuthHandler(uc *authusecase.Usecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var in authusecase.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.Register(c.Request.Context(), in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Created(c, gin.H{"message": "registration successful, please verify your email"})
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var in authusecase.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	deviceInfo := c.GetHeader("User-Agent")
	ip := c.ClientIP()

	pair, err := h.uc.Login(c.Request.Context(), in, deviceInfo, ip)
	if err != nil {
		if errors.Is(err, apperror.ErrAccountLocked) {
			response.Error(c, http.StatusTooManyRequests, err.Error())
			return
		}
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, pair)
}

// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	var in authusecase.LogoutInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.Logout(c.Request.Context(), in); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.NoContent(c)
}

// POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var in authusecase.RefreshInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	deviceInfo := c.GetHeader("User-Agent")
	ip := c.ClientIP()

	pair, err := h.uc.RefreshToken(c.Request.Context(), in, deviceInfo, ip)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, pair)
}

// POST /api/v1/auth/forgot-password
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var in authusecase.ForgotPasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	_ = h.uc.ForgotPassword(c.Request.Context(), in) // always 200 to avoid email enumeration
	response.Success(c, gin.H{"message": "if the email exists you will receive a reset link"})
}

// POST /api/v1/auth/reset-password
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var in authusecase.ResetPasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.ResetPassword(c.Request.Context(), in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, gin.H{"message": "password reset successful"})
}

// GET /api/v1/auth/verify-email?token=...
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		response.Error(c, http.StatusBadRequest, "token is required")
		return
	}
	if err := h.uc.VerifyEmail(c.Request.Context(), token); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, gin.H{"message": "email verified successfully"})
}

func appErrorStatus(err error) int {
	switch {
	case errors.Is(err, apperror.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperror.ErrEmailAlreadyExists),
		errors.Is(err, apperror.ErrUsernameAlreadyTaken):
		return http.StatusConflict
	case errors.Is(err, apperror.ErrInvalidCredentials),
		errors.Is(err, apperror.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, apperror.ErrAccountNotVerified),
		errors.Is(err, apperror.ErrAccountSuspended),
		errors.Is(err, apperror.ErrLinkLimitExceeded),
		errors.Is(err, apperror.ErrUsernameChangeCooldown):
		return http.StatusForbidden
	case errors.Is(err, apperror.ErrAccountLocked):
		return http.StatusTooManyRequests
	case errors.Is(err, apperror.ErrResetTokenExpired),
		errors.Is(err, apperror.ErrVerifyTokenExpired):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
