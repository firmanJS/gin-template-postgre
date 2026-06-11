package preview

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/fimz/gin-postgre-template/internal/middleware"
)

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
}

type Service interface {
	GetFile(path string) (string, string, error)
}

type service struct {
	allowedDir string
}

func NewService() Service {
	wd, _ := os.Getwd()
	absAllowed, _ := filepath.Abs(filepath.Join(wd, "uploads"))
	return &service{allowedDir: absAllowed}
}

func (s *service) GetFile(path string) (string, string, error) {
	clean := filepath.Clean(path)
	if strings.Contains(clean, "..") {
		return "", "", middleware.NewBadRequest("invalid path")
	}
	if filepath.IsAbs(clean) {
		return "", "", middleware.NewBadRequest("invalid path")
	}

	absPath, err := filepath.Abs(clean)
	if err != nil {
		return "", "", middleware.NewBadRequest("access denied")
	}

	resolvedPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", middleware.NewNotFound("file not found")
		}
		return "", "", middleware.NewBadRequest("access denied")
	}

	if !strings.HasPrefix(resolvedPath, s.allowedDir) {
		return "", "", middleware.NewBadRequest("access denied")
	}

	info, err := os.Stat(resolvedPath)
	if err != nil {
		return "", "", middleware.NewNotFound("file not found")
	}
	if info.IsDir() {
		return "", "", middleware.NewBadRequest("invalid path")
	}

	ext := strings.ToLower(filepath.Ext(resolvedPath))
	if !allowedExtensions[ext] {
		return "", "", middleware.NewBadRequest("file type not allowed")
	}

	return resolvedPath, filepath.Base(resolvedPath), nil
}
