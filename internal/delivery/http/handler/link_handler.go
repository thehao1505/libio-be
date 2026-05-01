package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/middleware"
	"github.com/libio/internal/delivery/http/response"
	linkusecase "github.com/libio/internal/usecase/link"
)

type LinkHandler struct {
	uc *linkusecase.Usecase
}

func NewLinkHandler(uc *linkusecase.Usecase) *LinkHandler {
	return &LinkHandler{uc: uc}
}

// GET /api/v1/links
func (h *LinkHandler) GetLinks(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	links, err := h.uc.GetLinks(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, links)
}

// POST /api/v1/links
func (h *LinkHandler) CreateLink(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	var in linkusecase.CreateLinkInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	link, err := h.uc.CreateLink(c.Request.Context(), userID, in)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Created(c, link)
}

// PUT /api/v1/links/:id
func (h *LinkHandler) UpdateLink(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	linkID := c.Param("id")
	var in linkusecase.UpdateLinkInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	link, err := h.uc.UpdateLink(c.Request.Context(), userID, linkID, in)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, link)
}

// DELETE /api/v1/links/:id
func (h *LinkHandler) DeleteLink(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	linkID := c.Param("id")
	if err := h.uc.DeleteLink(c.Request.Context(), userID, linkID); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}

// PATCH /api/v1/links/:id/toggle
func (h *LinkHandler) ToggleLink(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	linkID := c.Param("id")
	link, err := h.uc.ToggleLink(c.Request.Context(), userID, linkID)
	if err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.Success(c, link)
}

// PUT /api/v1/links/reorder
func (h *LinkHandler) ReorderLinks(c *gin.Context) {
	userID := c.GetString(middleware.UserIDKey)
	var in linkusecase.ReorderLinksInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.uc.ReorderLinks(c.Request.Context(), userID, in); err != nil {
		response.Error(c, appErrorStatus(err), err.Error())
		return
	}
	response.NoContent(c)
}
