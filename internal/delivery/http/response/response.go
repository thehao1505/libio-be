package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type R struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, R{Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, R{Data: data})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, R{Error: message})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
