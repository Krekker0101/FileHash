package auth

import (
    "errors"
    "fmt"
    "os"
    "time"

    "github.com/example/image-excel-service/internal/db"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
    "github.com/golang-jwt/jwt/v5"
)

type Service struct {
    DB *gorm.DB
    JWTSecret string
    Expire time.Duration
}

func New(db *gorm.DB) *Service {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "dev-secret"
    }
    return &Service{
        DB: db,
        JWTSecret: secret,
        Expire: 24 * time.Hour,
    }
}

func (s *Service) Register(email, password string) (*db.User, error) {
    if email == "" || password == "" {
        return nil, errors.New("email and password required")
    }
    var existing db.User
    if err := s.DB.Where("email = ?", email).First(&existing).Error; err == nil {
        return nil, fmt.Errorf("user already exists")
    } else if !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, err
    }
    ph, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }
    u := &db.User{
        Email: email,
        PasswordHash: string(ph),
    }
    if err := s.DB.Create(u).Error; err != nil {
        return nil, err
    }
    return u, nil
}

func (s *Service) Authenticate(email, password string) (*db.User, error) {
    var u db.User
    if err := s.DB.Where("email = ?", email).First(&u).Error; err != nil {
        return nil, errors.New("invalid credentials")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
        return nil, errors.New("invalid credentials")
    }
    return &u, nil
}

func (s *Service) GenerateToken(user *db.User) (string, error) {
    claims := jwt.MapClaims{
        "user_id": fmt.Sprintf("%d", user.ID),
        "exp": time.Now().Add(s.Expire).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.JWTSecret))
}

func (s *Service) ParseToken(tokenStr string) (map[string]interface{}, error) {
    tok, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(s.JWTSecret), nil
    })
    if err != nil {
        return nil, err
    }
    if claims, ok := tok.Claims.(jwt.MapClaims); ok && tok.Valid {
        return claims, nil
    }
    return nil, errors.New("invalid token")
}
