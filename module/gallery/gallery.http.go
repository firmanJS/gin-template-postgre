package gallery

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	r.POST("/galleries", h.Create)
	r.GET("/galleries", h.List)
	r.GET("/galleries/:id", h.GetByID)
	r.PUT("/galleries/:id", h.Update)
	r.DELETE("/galleries/:id", h.Delete)
}
