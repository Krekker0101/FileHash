package httpserver

import (
	"net/http"

	"github.com/example/image-excel-service/internal/config"
	"github.com/example/image-excel-service/internal/httpserver/routes"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewRouter(cfg *config.Config, log *zap.Logger, db *gorm.DB) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	authR := routes.NewAuthRoutes(db, log)
	r.Post("/register", authR.Register)
	r.Post("/login", authR.Login)

	upload := routes.NewUploadRoutes(cfg, log, db)
	excel := routes.NewExcelRoutes(cfg, log, db)
	image := routes.NewImageRoutes(cfg, log, db)

	r.Post("/upload", upload.Upload)
	r.Get("/image/{file_id}", image.GetDecrypted)
	r.Post("/json-to-excel", excel.JSONToExcel)

	return r
}
