package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/example/image-excel-service/internal/config"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/joho/godotenv"
	_ "modernc.org/sqlite" // pure-Go sqlite driver
)

type User struct {
	ID           uint `gorm:"primaryKey"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
	Name         string         `gorm:"size:255;not null"`
	Email        string         `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string         `gorm:"size:512"`
	Role         string         `gorm:"size:50;default:'user'"`
}

type ImageFile struct {
	ID          uint `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Filename    string         `gorm:"size:512;not null"`
	Path        string         `gorm:"size:1024;not null"`
	Size        int64
	ContentType string `gorm:"size:255"`
	UploadedBy  uint   `gorm:"index"`
	User        *User  `gorm:"foreignKey:UploadedBy"`
	Note        string `gorm:"type:text"`
}

type ExcelFile struct {
	ID         uint `gorm:"primaryKey"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	Filename   string         `gorm:"size:512;not null"`
	Path       string         `gorm:"size:1024;not null"`
	Rows       int
	UploadedBy uint
	User       *User  `gorm:"foreignKey:UploadedBy"`
	Note       string `gorm:"type:text"`
}

func ensureJWTSecret() {
	_ = godotenv.Load()
	_ = godotenv.Load(".env.example")

	if os.Getenv("JWT_SECRET") == "" {
		defaultSecret := "defaultsecretkey"
		os.Setenv("JWT_SECRET", defaultSecret)
		fmt.Println("[INFO] JWT_SECRET not set. Using default:", defaultSecret)
	}
}

func Open(cfg *config.Config) (*gorm.DB, error) {
	ensureJWTSecret()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default Postgres DSN (локально)
		dsn = "host=localhost user=postgres password=5432 dbname=filehash port=5432 sslmode=disable"
	}

	var db *gorm.DB
	var err error

	// SQLite fallback
	if strings.HasPrefix(dsn, "sqlite://") {
		path := strings.TrimPrefix(dsn, "sqlite://")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
		db, err = gorm.Open(sqlite.Open(path+"?_pragma=foreign_keys(1)"), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
	} else if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") || strings.Contains(dsn, "host=") {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
	} else {
		return nil, errors.New("unsupported DATABASE_URL, use sqlite:// or postgres:// or DSN with host=")
	}

	if err != nil {
		return nil, err
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)
	return db, nil
}

// Migrate applies schema changes
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&ImageFile{},
		&ExcelFile{},
	)
}

// RunMigrations — wrapper с логированием конечно если не будешь понимать!!!
func RunMigrations(cfg *config.Config, db *gorm.DB, log *zap.Logger) error {
	log.Info("running database migrations")
	if err := Migrate(db); err != nil {
		return fmt.Errorf("migrations failed: %w", err)
	}
	log.Info("database migrations completed")
	return nil
}
