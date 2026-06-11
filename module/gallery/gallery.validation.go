package gallery

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

type CreateGalleryRequest struct {
	Title string `json:"title" form:"title" binding:"required,min=1,max=200"`
}

type UpdateGalleryRequest struct {
	Title *string `json:"title" form:"title" binding:"omitempty,min=1,max=200"`
}

type ListGalleryQuery struct {
	Page    int    `form:"page" binding:"omitempty,min=1"`
	PerPage int    `form:"per_page" binding:"omitempty,min=1,max=100"`
	Search  string `form:"search"`
}

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

func validateFile(file *multipart.FileHeader) error {
	if file == nil {
		return nil
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return fmt.Errorf("file type %s not allowed, only jpg, jpeg, png, webp are accepted", ext)
	}

	if file.Size > 5*1024*1024 {
		return fmt.Errorf("file size exceeds 5MB limit")
	}

	return nil
}
