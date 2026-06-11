package todo

type CreateTodoRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=200"`
	Description string `json:"description" binding:"omitempty,max=1000"`
}

type UpdateTodoRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1,max=200"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
	IsCompleted *bool   `json:"is_completed" binding:"omitempty"`
}

type ListTodoQuery struct {
	Page    int    `form:"page" binding:"omitempty,min=1"`
	PerPage int    `form:"per_page" binding:"omitempty,min=1,max=100"`
	Search  string `form:"search" binding:"omitempty,max=200"`
	Title   string `form:"title" binding:"omitempty,max=200"`
}

type GetTodoParam struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}
