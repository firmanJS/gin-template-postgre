package gallery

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
	Create(req CreateGalleryRequest, filePath string) (*model.Gallery, error)
	FindByID(id string) (*model.Gallery, error)
	FindAll(limit, offset int, search string) ([]model.Gallery, error)
	Count(search string) (int, error)
	Update(id string, req UpdateGalleryRequest, filePath string) (*model.Gallery, error)
	SoftDelete(id string) (int64, error)
	ExistsByTitle(title string) (bool, error)
	ExistsByTitleExcluding(title string, excludeID string) (bool, error)
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(req CreateGalleryRequest, filePath string) (*model.Gallery, error) {
	var g model.Gallery
	var fileCol *string
	if filePath != "" {
		fileCol = &filePath
	}
	err := r.db.QueryRowx(
		`INSERT INTO galleries (title, file, created_at, updated_at)
		 VALUES ($1, $2, NOW(), NOW())
		 RETURNING id, title, file, created_at, updated_at`,
		req.Title, fileCol,
	).StructScan(&g)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == pqcode.UniqueViolation {
			return nil, middleware.NewConflict("title already exists")
		}
		return nil, fmt.Errorf("create gallery: %w", err)
	}
	return &g, nil
}

func (r *repository) FindByID(id string) (*model.Gallery, error) {
	var g model.Gallery
	err := r.db.Get(&g, `SELECT `+selectAllFields+` FROM galleries WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find gallery by id: %w", err)
	}
	return &g, nil
}

func (r *repository) FindAll(limit, offset int, search string) ([]model.Gallery, error) {
	var galleries []model.Gallery
	err := r.db.Select(&galleries,
		`SELECT `+selectAllFields+` FROM galleries
		 WHERE deleted_at IS NULL
		   AND ($1 = '' OR title ILIKE '%' || $1 || '%')
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		search, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("find all galleries: %w", err)
	}
	if galleries == nil {
		galleries = []model.Gallery{}
	}
	return galleries, nil
}

func (r *repository) Count(search string) (int, error) {
	var total int
	err := r.db.Get(&total,
		`SELECT COUNT(*) FROM galleries
		 WHERE deleted_at IS NULL
		   AND ($1 = '' OR title ILIKE '%' || $1 || '%')`,
		search,
	)
	if err != nil {
		return 0, fmt.Errorf("count galleries: %w", err)
	}
	return total, nil
}

func (r *repository) Update(id string, req UpdateGalleryRequest, filePath string) (*model.Gallery, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var existing model.Gallery
	err = tx.Get(&existing, `SELECT `+selectAllFields+` FROM galleries WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find gallery for update: %w", err)
	}

	if req.Title != nil {
		var exists bool
		err = tx.Get(&exists,
			`SELECT EXISTS(SELECT 1 FROM galleries WHERE title = $1 AND deleted_at IS NULL AND id != $2)`,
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

	if filePath != "" {
		existing.File = &filePath
	}

	if req.Title == nil && filePath == "" {
		tx.Rollback()
		return &existing, nil
	}

	existing.UpdatedAt = time.Now()

	_, err = tx.Exec(
		`UPDATE galleries SET title=$1, file=$2, updated_at=$3 WHERE id=$4`,
		existing.Title, existing.File, existing.UpdatedAt, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update gallery: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &existing, nil
}

func (r *repository) SoftDelete(id string) (int64, error) {
	result, err := r.db.Exec(
		`UPDATE galleries SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return 0, fmt.Errorf("soft delete gallery: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows, nil
}

func (r *repository) ExistsByTitle(title string) (bool, error) {
	var exists bool
	err := r.db.Get(&exists,
		`SELECT EXISTS(SELECT 1 FROM galleries WHERE title = $1 AND deleted_at IS NULL)`,
		title,
	)
	if err != nil {
		return false, fmt.Errorf("check title exists: %w", err)
	}
	return exists, nil
}

func (r *repository) ExistsByTitleExcluding(title string, excludeID string) (bool, error) {
	var exists bool
	err := r.db.Get(&exists,
		`SELECT EXISTS(SELECT 1 FROM galleries WHERE title = $1 AND deleted_at IS NULL AND id != $2)`,
		title, excludeID,
	)
	if err != nil {
		return false, fmt.Errorf("check title exists: %w", err)
	}
	return exists, nil
}
