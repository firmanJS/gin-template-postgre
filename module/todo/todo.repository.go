package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/fimz/gin-postgre-template/internal/model"
	"github.com/fimz/gin-postgre-template/internal/pkg/pqcode"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type Repository interface {
	Create(req CreateTodoRequest) (*model.Todo, error)
	FindByID(id int64) (*model.Todo, error)
	FindAll(limit, offset int, search, title string) ([]model.Todo, error)
	Count(search, title string) (int, error)
	Update(id int64, req UpdateTodoRequest) (*model.Todo, error)
	SoftDelete(id int64) (int64, error)
	ExistsByTitle(title string) (bool, error)
	ExistsByTitleExcluding(title string, excludeID int64) (bool, error)
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ExistsByTitle(title string) (bool, error) {
	var exists bool
	err := r.db.Get(&exists,
		`SELECT EXISTS(SELECT 1 FROM todos WHERE title = $1 AND deleted_at IS NULL)`,
		title,
	)
	if err != nil {
		return false, fmt.Errorf("check title exists: %w", err)
	}
	return exists, nil
}

func (r *repository) ExistsByTitleExcluding(title string, excludeID int64) (bool, error) {
	var exists bool
	err := r.db.Get(&exists,
		`SELECT EXISTS(SELECT 1 FROM todos WHERE title = $1 AND deleted_at IS NULL AND id != $2)`,
		title, excludeID,
	)
	if err != nil {
		return false, fmt.Errorf("check title exists: %w", err)
	}
	return exists, nil
}

func (r *repository) Create(req CreateTodoRequest) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.QueryRowx(
		`INSERT INTO todos (title, description, created_at, updated_at)
		 VALUES ($1, $2, NOW(), NOW())
		 RETURNING id, created_at`,
		req.Title, req.Description,
	).StructScan(&todo)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == pqcode.UniqueViolation {
			return nil, middleware.NewConflict("title already exists")
		}
		return nil, fmt.Errorf("create todo: %w", err)
	}
	return &todo, nil
}

func (r *repository) FindByID(id int64) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.Get(&todo, `SELECT `+selectAllFields+` FROM todos WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find todo by id: %w", err)
	}
	return &todo, nil
}

func (r *repository) FindAll(limit, offset int, search, title string) ([]model.Todo, error) {
	var todos []model.Todo
	err := r.db.Select(&todos,
		`SELECT `+selectAllFields+` FROM todos
		 WHERE deleted_at IS NULL
		   AND ($1 = '' OR title ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')
		   AND ($2 = '' OR title = $2)
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		search, title, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("find all todos: %w", err)
	}
	if todos == nil {
		todos = []model.Todo{}
	}
	return todos, nil
}

func (r *repository) Count(search, title string) (int, error) {
	var total int
	err := r.db.Get(&total,
		`SELECT COUNT(*) FROM todos
		 WHERE deleted_at IS NULL
		   AND ($1 = '' OR title ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')
		   AND ($2 = '' OR title = $2)`,
		search, title,
	)
	if err != nil {
		return 0, fmt.Errorf("count todos: %w", err)
	}
	return total, nil
}

func (r *repository) Update(id int64, req UpdateTodoRequest) (*model.Todo, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var existing model.Todo
	err = tx.Get(&existing, `SELECT `+selectAllFields+` FROM todos WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find todo for update: %w", err)
	}

	if req.Title != nil {
		var exists bool
		err = tx.Get(&exists,
			`SELECT EXISTS(SELECT 1 FROM todos WHERE title = $1 AND deleted_at IS NULL AND id != $2)`,
			*req.Title, id,
		)
		if err != nil {
			return nil, fmt.Errorf("check title uniqueness: %w", err)
		}
		if exists {
			return nil, middleware.NewConflict("title already exists")
		}
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.IsCompleted != nil {
		existing.IsCompleted = *req.IsCompleted
	}
	existing.UpdatedAt = time.Now()

	_, err = tx.Exec(
		`UPDATE todos SET title=$1, description=$2, is_completed=$3, updated_at=$4 WHERE id=$5`,
		existing.Title, existing.Description, existing.IsCompleted, existing.UpdatedAt, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update todo: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &existing, nil
}

func (r *repository) SoftDelete(id int64) (int64, error) {
	result, err := r.db.Exec(
		`UPDATE todos SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return 0, fmt.Errorf("soft delete todo: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows, nil
}
