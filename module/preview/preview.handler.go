package preview

import (
	"strings"

	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Preview(c *gin.Context) {
	rawPath := c.Param("filepath")

	if rawPath == "" || rawPath == "/" {
		_ = c.Error(middleware.NewBadRequest("file path is required"))
		return
	}

	path := strings.TrimPrefix(rawPath, "/")

	filePath, filename, err := h.svc.GetFile(path)
	if err != nil {
		_ = c.Error(err)
		return
	}

	if c.Query("download") == "true" {
		c.FileAttachment(filePath, filename)
		return
	}

	c.File(filePath)
}
