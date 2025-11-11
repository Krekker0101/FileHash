package routes

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"github.com/example/image-excel-service/internal/config"
	"github.com/example/image-excel-service/internal/services/crypto"
	"github.com/example/image-excel-service/internal/services/jwttok"
	"github.com/example/image-excel-service/internal/services/storage"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ImageRoutes struct {
	cfg *config.Config
	log *zap.Logger
	db  *gorm.DB
}

func NewImageRoutes(cfg *config.Config, log *zap.Logger, db *gorm.DB) *ImageRoutes {
	return &ImageRoutes{cfg: cfg, log: log, db: db}
}

func (ir *ImageRoutes) GetDecrypted(w http.ResponseWriter, r *http.Request) {
	fileID := chi.URLParam(r, "file_id")
	if fileID == "" {
		httpError(w, http.StatusBadRequest, "file_id required")
		return
	}
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		httpError(w, http.StatusForbidden, "missing bearer token")
		return
	}
	token := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := jwttok.ParseAndValidate(ir.cfg.JWTSecret, token)
	if err != nil {
		httpError(w, http.StatusForbidden, "invalid token")
		return
	}
	if claims.FileID != fileID {
		httpError(w, http.StatusForbidden, "token does not match file")
		return
	}
	key, err := base64.StdEncoding.DecodeString(claims.KeyB64)
	if err != nil || len(key) != 32 {
		httpError(w, http.StatusForbidden, "invalid key in token")
		return
	}
	meta, err := storage.GetFileByID(ir.db, fileID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httpError(w, http.StatusNotFound, "file not found")
			return
		}
		httpError(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	blob, err := storage.LoadEncrypted(ir.cfg.UploadsDir, meta.StoredPath)
	if err != nil {
		httpError(w, http.StatusNotFound, "file not found")
		return
	}
	if len(blob) < 12 {
		httpError(w, http.StatusInternalServerError, "ciphertext corrupted")
		return
	}
	nonce := blob[:12]
	ct := blob[12:]
	plain, err := crypto.DecryptGCM(key, nonce, ct)
	if err != nil {
		httpError(w, http.StatusForbidden, "decryption failed")
		return
	}
	mime := meta.MIMEType
	w.Header().Set("Content-Type", mime)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(plain)
}
