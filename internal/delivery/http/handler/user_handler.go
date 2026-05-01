package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/middleware"
	"github.com/libio/internal/delivery/http/response"
	userusecase "github.com/libio/internal/usecase/user"
)

type UserHandler struct {
	uc *userusecase.Usecase
}

func NewUserHandler(uc *userusecase.Usecase) *UserHandler {
	return &UserHandler{uc: uc}
}

// GET /api/v1/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	profile, err := h.uc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if profile == nil {
		response.Error(c, http.StatusNotFound, "profile not found")
		return
	}
	response.Success(c, profile)
}

// PUT /api/v1/profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	var in userusecase.UpdateProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	profile, err := h.uc.UpdateProfile(c.Request.Context(), userID, in)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, profile)
}

// PUT /api/v1/profile/avatar (multipart/form-data, field: avatar, max 5MB)
func (h *UserHandler) UpdateAvatar(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "avatar file is required")
		return
	}
	defer file.Close()

	const maxSize = 5 << 20 // 5 MB
	if header.Size > maxSize {
		response.Error(c, http.StatusRequestEntityTooLarge, "avatar must be smaller than 5 MB")
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/jpeg"
	}

	profile, err := h.uc.UpdateAvatar(c.Request.Context(), userID, data, contentType)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, profile)
}

// GET /api/v1/profile/check-username?username=...
func (h *UserHandler) CheckUsername(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		response.Error(c, http.StatusBadRequest, "username is required")
		return
	}
	// If authenticated, exclude own user from collision check
	userID := c.GetString(middleware.UserIDKey)
	available, err := h.uc.CheckUsernameAvailable(c.Request.Context(), username, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"available": available, "username": username})
}

// PUT /api/v1/profile/password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	var in userusecase.ChangePasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.ChangePassword(c.Request.Context(), userID, in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}

// DELETE /api/v1/profile
func (h *UserHandler) DeleteAccount(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	var in userusecase.DeleteAccountInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.DeleteAccount(c.Request.Context(), userID, in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}
