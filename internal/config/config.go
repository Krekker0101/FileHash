package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v10"
)

type Config struct {
	Env        string `env:"APP_ENV" envDefault:"development"`
	Host       string `env:"HOST" envDefault:"0.0.0.0"`
	Port       int    `env:"PORT" envDefault:"8080"`
	UploadsDir string `env:"UPLOADS_DIR" envDefault:"uploads"`

	// JWT
	JWTSecret         string        `env:"JWT_SECRET,required"`
	JWTTTL            time.Duration `env:"JWT_TTL" envDefault:"15m"`
	MaxUploadMB       int64         `env:"MAX_UPLOAD_MB" envDefault:"20"`
	AllowedImageMIMEs []string      `env:"-"` // fixed in code

	// Database
	DBPath string `env:"DB_PATH" envDefault:"data/app.db"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}
	cfg.AllowedImageMIMEs = []string{"image/png", "image/jpeg"}
	return cfg, nil
}

func (c *Config) HTTPAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
