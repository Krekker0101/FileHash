package jwttok

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	KeyB64 string `json:"key"`
	FileID string `json:"file_id"`
	Exp    int64  `json:"exp"`
}

func (c Claims) toMap() jwt.MapClaims {
	return jwt.MapClaims{
		"user_id": c.UserID,
		"key":     c.KeyB64,
		"file_id": c.FileID,
		"exp":     c.Exp,
	}
}

func Generate(secret string, claims Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims.toMap())
	return token.SignedString([]byte(secret))
}

func ParseAndValidate(secret string, tokenStr string) (Claims, error) {
	var out Claims
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return out, err
	}
	if !token.Valid {
		return out, errors.New("invalid token")
	}
	mc, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return out, errors.New("invalid claims")
	}
	if expVal, ok := mc["exp"].(float64); ok {
		if int64(expVal) < time.Now().Unix() {
			return out, errors.New("token expired")
		}
		out.Exp = int64(expVal)
	}
	if v, ok := mc["user_id"].(string); ok {
		out.UserID = v
	}
	if v, ok := mc["key"].(string); ok {
		out.KeyB64 = v
	}
	if v, ok := mc["file_id"].(string); ok {
		out.FileID = v
	}
	if out.KeyB64 == "" || out.FileID == "" {
		return out, errors.New("missing fields")
	}
	return out, nil
}


