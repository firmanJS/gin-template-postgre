package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status  bool  `json:"status"`
	Message any   `json:"message"`
	Data    any   `json:"data"`
	Meta    *Meta `json:"meta,omitempty"`
}

type Meta struct {
	TotalPerPage int `json:"total_per_page"`
	Page         int `json:"page"`
	Limit        int `json:"limit"`
	TotalData    int `json:"total_data"`
	TotalPage    int `json:"total_page"`
}

func JSON(c *gin.Context, status int, msg any, data any) {
	c.JSON(status, Response{
		Status:  true,
		Message: msg,
		Data:    data,
	})
}

func JSONWithMeta(c *gin.Context, status int, msg any, data any, meta *Meta) {
	c.JSON(status, Response{
		Status:  true,
		Message: msg,
		Data:    data,
		Meta:    meta,
	})
}

func Error(c *gin.Context, status int, msg any) {
	c.AbortWithStatusJSON(status, Response{
		Status:  false,
		Message: msg,
		Data:    nil,
	})
}

func Created(c *gin.Context, msg any, data any) {
	JSON(c, http.StatusCreated, msg, data)
}

func OK(c *gin.Context, msg any, data any) {
	JSON(c, http.StatusOK, msg, data)
}

func NoContent(c *gin.Context) {
	c.JSON(http.StatusNoContent, nil)
}
