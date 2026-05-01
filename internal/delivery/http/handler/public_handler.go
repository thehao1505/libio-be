package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/libio/internal/delivery/http/response"
	"github.com/libio/internal/domain/repository"
)

type PublicHandler struct {
	profileRepo repository.ProfileRepository
	linkRepo    repository.LinkRepository
}

func NewPublicHandler(profileRepo repository.ProfileRepository, linkRepo repository.LinkRepository) *PublicHandler {
	return &PublicHandler{profileRepo: profileRepo, linkRepo: linkRepo}
}

// GET /api/v1/public/:username
func (h *PublicHandler) GetPublicProfile(c *gin.Context) {
	username := c.Param("username")

	profile, err := h.profileRepo.FindByUsername(c.Request.Context(), username)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if profile == nil || !profile.IsPublic {
		response.Error(c, http.StatusNotFound, "profile not found")
		return
	}

	links, err := h.linkRepo.FindByProfileID(c.Request.Context(), profile.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter only active links
	active := links[:0]
	for _, l := range links {
		if l.IsActive {
			active = append(active, l)
		}
	}

	response.Success(c, gin.H{
		"profile": profile,
		"links":   active,
	})
}
