package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FileMeta struct {
	ID           string `gorm:"column:id;primaryKey"`
	OriginalName string `gorm:"column:original_name"`
	StoredPath   string `gorm:"column:stored_path"`
	MIMEType     string `gorm:"column:mime_type"`
	SizeBytes    int64  `gorm:"column:size_bytes"`
	CreatedAt    string `gorm:"column:created_at"`
}

func (FileMeta) TableName() string { return "files" }

// SaveEncrypted saves encrypted bytes into uploads/encrypted/<YYYY-MM-DD>/<ext>/<uuid>.enc
// Returns a path relative to uploads dir for persistence.
func SaveEncrypted(root string, data []byte, ext string) (string, error) {
	date := time.Now().Format("2006-01-02")
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		ext = "bin"
	}
	dir := filepath.Join(root, "encrypted", date, ext)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%d.enc", time.Now().UnixNano())
	full := filepath.Join(dir, filename)
	if err := os.WriteFile(full, data, 0o600); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, full)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func LoadEncrypted(root, relPath string) ([]byte, error) {
	// normalize to prevent traversal
	clean := filepath.Clean(relPath)
	full := filepath.Join(root, clean)
	if !strings.HasPrefix(full, filepath.Clean(root)+string(os.PathSeparator)) {
		return nil, errors.New("invalid path")
	}
	return os.ReadFile(full)
}

func RecordFile(db *gorm.DB, id string, originalName string, storedPath string, mime string, size int64) error {
	meta := FileMeta{
		ID:           id,
		OriginalName: originalName,
		StoredPath:   storedPath,
		MIMEType:     mime,
		SizeBytes:    size,
		CreatedAt:    time.Now().Format(time.RFC3339),
	}
	return db.Create(&meta).Error
}

func GetFileByID(db *gorm.DB, id string) (FileMeta, error) {
	var m FileMeta
	err := db.First(&m, "id = ?", id).Error
	return m, err
}


