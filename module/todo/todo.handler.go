package todo

import (
	"net/http"
	"strconv"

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
	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}

	todo, err := h.svc.Create(req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Created(c, "create data successfully", todo)
}

func (h *Handler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		_ = c.Error(middleware.NewBadRequest("Invalid id"))
		return
	}

	todo, err := h.svc.GetByID(id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "get data successfully", todo)
}

func (h *Handler) List(c *gin.Context) {
	var query ListTodoQuery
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

	todos, total, err := h.svc.List(query)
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
		TotalPerPage: len(todos),
		Page:         query.Page,
		Limit:        query.PerPage,
		TotalData:    total,
		TotalPage:    totalPage,
	}

	response.JSONWithMeta(c, http.StatusOK, "get data successfully", todos, meta)
}

func (h *Handler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		_ = c.Error(middleware.NewBadRequest("Invalid id"))
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}

	todo, err := h.svc.Update(id, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "update data successfully", todo)
}

func (h *Handler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		_ = c.Error(middleware.NewBadRequest("Invalid id"))
		return
	}

	if err := h.svc.Delete(id); err != nil {
		_ = c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *Handler) GetByIDParam(c *gin.Context, id int64) {
	todo, err := h.svc.GetByID(id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "get data successfully", todo)
}

func (h *Handler) UpdateParam(c *gin.Context, id int64) {
	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}

	todo, err := h.svc.Update(id, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "update data successfully", todo)
}

func (h *Handler) DeleteParam(c *gin.Context, id int64) {
	if err := h.svc.Delete(id); err != nil {
		_ = c.Error(err)
		return
	}

	response.NoContent(c)
}
