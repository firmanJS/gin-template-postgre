package gallery

import (
	"net/http"

	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/fimz/gin-postgre-template/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c *gin.Context) {
	title := c.PostForm("title")
	file, _ := c.FormFile("file")

	if title == "" && file == nil {
		_ = c.Error(middleware.NewBadRequest("request body is empty"))
		return
	}
	req := CreateGalleryRequest{Title: title}

	if file != nil {
		if err := validateFile(file); err != nil {
			_ = c.Error(middleware.NewBadRequest(err.Error()))
			return
		}
	}

	g, err := h.svc.Create(req, file)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Created(c, "create data successfully", g)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	g, err := h.svc.GetByID(id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "get data successfully", g)
}

func (h *Handler) List(c *gin.Context) {
	var query ListGalleryQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		_ = c.Error(err)
		return
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 || query.PerPage > 100 {
		query.PerPage = 10
	}

	galleries, total, err := h.svc.List(query)
	if err != nil {
		_ = c.Error(err)
		return
	}

	totalPage := 0
	if query.PerPage > 0 {
		totalPage = total / query.PerPage
		if total%query.PerPage > 0 {
			totalPage++
		}
	}

	meta := &response.Meta{
		TotalPerPage: len(galleries),
		Page:         query.Page,
		Limit:        query.PerPage,
		TotalData:    total,
		TotalPage:    totalPage,
	}

	response.JSONWithMeta(c, http.StatusOK, "get data successfully", galleries, meta)
}

func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")

	var title *string
	if t := c.PostForm("title"); t != "" {
		title = &t
	}
	req := UpdateGalleryRequest{Title: title}

	file, _ := c.FormFile("file")
	if file != nil {
		if err := validateFile(file); err != nil {
			_ = c.Error(middleware.NewBadRequest(err.Error()))
			return
		}
	}

	g, err := h.svc.Update(id, req, file)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "update data successfully", g)
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.svc.Delete(id); err != nil {
		_ = c.Error(err)
		return
	}

	response.NoContent(c)
}
