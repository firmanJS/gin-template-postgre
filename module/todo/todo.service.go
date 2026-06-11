package todo

import (
	"fmt"

	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/fimz/gin-postgre-template/internal/model"
)

type Service interface {
	Create(req CreateTodoRequest) (*model.Todo, error)
	GetByID(id int64) (*model.Todo, error)
	List(query ListTodoQuery) ([]model.Todo, int, error)
	Update(id int64, req UpdateTodoRequest) (*model.Todo, error)
	Delete(id int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(req CreateTodoRequest) (*model.Todo, error) {
	exists, err := s.repo.ExistsByTitle(req.Title)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, middleware.NewConflict("title already exists")
	}

	return s.repo.Create(req)
}

func (s *service) GetByID(id int64) (*model.Todo, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, middleware.NewNotFound(fmt.Sprintf("Todo with id %d not found", id))
	}
	return todo, nil
}

func (s *service) List(query ListTodoQuery) ([]model.Todo, int, error) {
	offset := (query.Page - 1) * query.PerPage

	total, err := s.repo.Count(query.Search, query.Title)
	if err != nil {
		return nil, 0, err
	}

	todos, err := s.repo.FindAll(query.PerPage, offset, query.Search, query.Title)
	if err != nil {
		return nil, 0, err
	}

	return todos, total, nil
}

func (s *service) Update(id int64, req UpdateTodoRequest) (*model.Todo, error) {
	if req.Title != nil {
		exists, err := s.repo.ExistsByTitleExcluding(*req.Title, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, middleware.NewConflict("title already exists")
		}
	}

	todo, err := s.repo.Update(id, req)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, middleware.NewNotFound(fmt.Sprintf("Todo with id %d not found", id))
	}
	return todo, nil
}

func (s *service) Delete(id int64) error {
	rows, err := s.repo.SoftDelete(id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return middleware.NewNotFound(fmt.Sprintf("Todo with id %d not found", id))
	}
	return nil
}
