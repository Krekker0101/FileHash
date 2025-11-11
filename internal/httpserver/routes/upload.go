package routes

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/example/image-excel-service/internal/config"
	"github.com/example/image-excel-service/internal/services/crypto"
	"github.com/example/image-excel-service/internal/services/jwttok"
	"github.com/example/image-excel-service/internal/services/storage"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UploadRoutes struct {
	cfg *config.Config
	log *zap.Logger
	db  *gorm.DB
}

func NewUploadRoutes(cfg *config.Config, log *zap.Logger, db *gorm.DB) *UploadRoutes {
	return &UploadRoutes{cfg: cfg, log: log, db: db}
}

type uploadResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	FileID  string `json:"file_id"`
	Token   string `json:"token"`
}

func (u *UploadRoutes) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(u.cfg.MaxUploadMB * 1024 * 1024); err != nil {
		httpError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		httpError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	mime := hdr.Header.Get("Content-Type")
	if !isAllowedMime(u.cfg.AllowedImageMIMEs, mime) {
		httpError(w, http.StatusBadRequest, "unsupported mime type")
		return
	}

	userID := strings.TrimSpace(r.FormValue("user_id"))

	data, err := io.ReadAll(io.LimitReader(file, u.cfg.MaxUploadMB*1024*1024+1))
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to read file")
		return
	}
	if int64(len(data)) > u.cfg.MaxUploadMB*1024*1024 {
		httpError(w, http.StatusRequestEntityTooLarge, "file too large")
		return
	}

	aesKey := make([]byte, 32)
	if _, err := rand.Read(aesKey); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to generate key")
		return
	}

	encData, nonce, err := crypto.EncryptGCM(aesKey, data)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "encryption failed")
		return
	}

	fileID := uuid.New().String()

	payload := append(nonce, encData...)
	ext := normalizeExt(hdr.Filename)
	storedPath, err := storage.SaveEncrypted(u.cfg.UploadsDir, payload, ext)
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to store file")
		return
	}

	if err := storage.RecordFile(u.db, fileID, hdr.Filename, storedPath, mime, int64(len(payload))); err != nil {
		httpError(w, http.StatusInternalServerError, "failed to record metadata")
		return
	}

	ttl := u.cfg.JWTTTL
	token, err := jwttok.Generate(u.cfg.JWTSecret, jwttok.Claims{
		UserID: userID,
		KeyB64: base64.StdEncoding.EncodeToString(aesKey),
		Exp:    time.Now().Add(ttl).Unix(),
		FileID: fileID,
	})
	if err != nil {
		httpError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	resp := uploadResponse{
		Status:  "success",
		Message: "File encrypted and saved",
		FileID:  fileID,
		Token:   token,
	}
	writeJSON(w, http.StatusOK, resp)
}

func isAllowedMime(allow []string, m string) bool {
	for _, a := range allow {
		if a == m {
			return true
		}
	}
	return false
}

func normalizeExt(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	switch ext {
	case "jpeg":
		return "jpg"
	case "jpg", "png":
		return ext
	default:
		return "bin"
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"status": "error", "message": msg})
}
