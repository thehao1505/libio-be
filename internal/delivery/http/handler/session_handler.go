package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/middleware"
	"github.com/libio/internal/delivery/http/response"
	"github.com/libio/internal/domain/apperror"
	"github.com/libio/internal/domain/repository"
)

type SessionHandler struct {
	tokenRepo repository.RefreshTokenRepository
}

func NewSessionHandler(tokenRepo repository.RefreshTokenRepository) *SessionHandler {
	return &SessionHandler{tokenRepo: tokenRepo}
}

// GET /api/v1/sessions
func (h *SessionHandler) ListSessions(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	tokens, err := h.tokenRepo.ListActiveByUserID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, tokens)
}

// DELETE /api/v1/sessions/:id
func (h *SessionHandler) RevokeSession(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	sessionID := c.Param("id")

	token, err := h.tokenRepo.FindByID(c.Request.Context(), sessionID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if token == nil || token.UserID != userID {
		response.Error(c, http.StatusNotFound, apperror.ErrNotFound.Error())
		return
	}
	if err := h.tokenRepo.RevokeByID(c.Request.Context(), sessionID); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.NoContent(c)
}
