package routes

import (
	"encoding/json"
	"net/http"

	"github.com/example/image-excel-service/internal/services/auth"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AuthRoutes struct {
	svc *auth.Service
	log *zap.Logger
}

func NewAuthRoutes(db *gorm.DB, log *zap.Logger) *AuthRoutes {
	return &AuthRoutes{
		svc: auth.New(db),
		log: log,
	}
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *AuthRoutes) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	u, err := a.svc.Register(req.Email, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": u.ID, "email": u.Email})
}

func (a *AuthRoutes) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	u, err := a.svc.Authenticate(req.Email, req.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	tok, err := a.svc.GenerateToken(u)
	if err != nil {
		a.log.Error("token generation failed", zap.Error(err))
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"token": tok})
}
