package transport

import (
	nethttp "net/http"

	"github.com/fimz/gin-postgre-template/internal/config"
	"github.com/fimz/gin-postgre-template/internal/middleware"
	"github.com/fimz/gin-postgre-template/internal/pkg/response"
	gallery "github.com/fimz/gin-postgre-template/module/gallery"
	preview "github.com/fimz/gin-postgre-template/module/preview"
	todo "github.com/fimz/gin-postgre-template/module/todo"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

func NewRouter(db *sqlx.DB, cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestLogger(), middleware.RecoveryHandler(), middleware.ErrorHandler())
	r.Use(middleware.SecurityHeaders(middleware.SecurityConfig{
		CSP: cfg.CSPDirective,
	}))

	api := r.Group("/api/v1")

	todoRepo := todo.NewRepository(db)
	todoSvc := todo.NewService(todoRepo)
	todoHdl := todo.NewHandler(todoSvc)
	todo.RegisterRoutes(api, todoHdl)

	galleryRepo := gallery.NewRepository(db)
	gallerySvc := gallery.NewService(galleryRepo)
	galleryHdl := gallery.NewHandler(gallerySvc)
	gallery.RegisterRoutes(api, galleryHdl)

	previewSvc := preview.NewService()
	previewHdl := preview.NewHandler(previewSvc)
	preview.RegisterRoutes(api, previewHdl)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(nethttp.StatusOK, gin.H{"status": "ok"})
	})

	r.NoRoute(func(c *gin.Context) {
		logrus.WithFields(logrus.Fields{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"query":  c.Request.URL.RawQuery,
		}).Warn("route not found")
		response.Error(c, nethttp.StatusNotFound, "Route not found")
	})

	return r
}
