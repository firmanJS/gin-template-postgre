package gallery

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/fimz/gin-postgre-template/internal/model"
	"github.com/google/uuid"
)

type Service interface {
	Create(req CreateGalleryRequest, file *multipart.FileHeader) (*model.Gallery, error)
	GetByID(id string) (*model.Gallery, error)
	List(query ListGalleryQuery) ([]model.Gallery, int, error)
	Update(id string, req UpdateGalleryRequest, file *multipart.FileHeader) (*model.Gallery, error)
	Delete(id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(req CreateGalleryRequest, file *multipart.FileHeader) (*model.Gallery, error) {
	exists, err := s.repo.ExistsByTitle(req.Title)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, middleware.NewConflict("title already exists")
	}

	var filePath string
	if file != nil {
		filePath, err = saveFile(file)
		if err != nil {
			return nil, middleware.NewBadRequest(err.Error())
		}
	}

	g, err := s.repo.Create(req, filePath)
	if err != nil {
		if filePath != "" {
			os.Remove(filePath)
		}
		return nil, err
	}
	return g, nil
}

func (s *service) GetByID(id string) (*model.Gallery, error) {
	g, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if g == nil {
		return nil, middleware.NewNotFound(fmt.Sprintf("Gallery with id %s not found", id))
	}
	return g, nil
}

func (s *service) List(query ListGalleryQuery) ([]model.Gallery, int, error) {
	offset := (query.Page - 1) * query.PerPage

	total, err := s.repo.Count(query.Search)
	if err != nil {
		return nil, 0, err
	}

	galleries, err := s.repo.FindAll(query.PerPage, offset, query.Search)
	if err != nil {
		return nil, 0, err
	}

	return galleries, total, nil
}

func (s *service) Update(id string, req UpdateGalleryRequest, file *multipart.FileHeader) (*model.Gallery, error) {
	if req.Title != nil {
		exists, err := s.repo.ExistsByTitleExcluding(*req.Title, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, middleware.NewConflict("title already exists")
		}
	}

	var newFilePath string
	if file != nil {
		var err error
		newFilePath, err = saveFile(file)
		if err != nil {
			return nil, middleware.NewBadRequest(err.Error())
		}
	}

	oldGallery, err := s.repo.FindByID(id)
	if err != nil {
		if newFilePath != "" {
			os.Remove(newFilePath)
		}
		return nil, err
	}
	if oldGallery == nil {
		if newFilePath != "" {
			os.Remove(newFilePath)
		}
		return nil, middleware.NewNotFound(fmt.Sprintf("Gallery with id %s not found", id))
	}

	g, err := s.repo.Update(id, req, newFilePath)
	if err != nil {
		if newFilePath != "" {
			os.Remove(newFilePath)
		}
		return nil, err
	}

	if newFilePath != "" && oldGallery.File != nil {
		os.Remove(*oldGallery.File)
	}

	return g, nil
}

func (s *service) Delete(id string) error {
	g, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if g == nil {
		return middleware.NewNotFound(fmt.Sprintf("Gallery with id %s not found", id))
	}

	rows, err := s.repo.SoftDelete(id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return middleware.NewNotFound(fmt.Sprintf("Gallery with id %s not found", id))
	}

	if g.File != nil {
		os.Remove(*g.File)
	}

	return nil
}

func saveFile(file *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	uploadDir := "uploads/gallery"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("create upload dir: %w", err)
	}

	filename := uuid.New().String() + ext
	filePath := filepath.Join(uploadDir, filename)

	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("open uploaded file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("save file: %w", err)
	}

	return filePath, nil
}
