package handlers

import (
	"_go/internal/auth"
	"_go/internal/cache"
	"_go/internal/config"
	"_go/internal/logger"
	"_go/internal/models"
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB  *gorm.DB
	RDS *cache.Redis
	Cfg config.Config
	Log *logger.Logger
}

type signupReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewAuthHandler(db *gorm.DB, rds *cache.Redis, cfg config.Config, log *logger.Logger) *AuthHandler {
	return &AuthHandler{DB: db, RDS: rds, Cfg: cfg, Log: log}
}

func (h *AuthHandler) Signup(c *gin.Context) {
	var req signupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request"})
		return
	}
	if req.Email == "" || req.Password == "" {
		c.JSON(400, gin.H{"error": "missing_fields"})
		return
	}
	var count int64
	h.DB.Model(&models.User{}).Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		c.JSON(409, gin.H{"error": "email_in_use"})
		return
	}
	ph, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	u := models.User{Name: req.Name, Email: strings.ToLower(req.Email), PasswordHash: string(ph)}
	if err := h.DB.Create(&u).Error; err != nil {
		c.JSON(500, gin.H{"error": "server_error"})
		return
	}
	c.JSON(201, gin.H{"id": u.ID, "name": u.Name, "email": u.Email})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request"})
		return
	}
	var u models.User
	if err := h.DB.Where("email = ?", strings.ToLower(req.Email)).First(&u).Error; err != nil {
		c.JSON(401, gin.H{"error": "invalid_credentials"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "invalid_credentials"})
		return
	}
	tok, jti, err := auth.GenerateToken(h.Cfg, u.ID, u.Email)
	if err != nil {
		c.JSON(500, gin.H{"error": "server_error"})
		return
	}
	_ = h.RDS.StoreToken(context.Background(), u.ID, jti, tok, h.Cfg.TokenTTLMin)
	c.JSON(200, gin.H{"token": tok, "user": gin.H{"id": u.ID, "name": u.Name, "email": u.Email}})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	ah := c.GetHeader("Authorization")
	if !strings.HasPrefix(ah, "Bearer ") {
		c.JSON(400, gin.H{"error": "missing_token"})
		return
	}
	tok := strings.TrimSpace(strings.TrimPrefix(ah, "Bearer "))
	claims, err := auth.ParseToken(h.Cfg, tok)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid_token"})
		return
	}
	_ = h.RDS.DeleteToken(context.Background(), claims.UserID, claims.ID)
	c.JSON(200, gin.H{"ok": true})
}

func (h *AuthHandler) Me(c *gin.Context) {
	uidAny, _ := c.Get("user_id")
	uid, _ := uidAny.(uint)
	var u models.User
	if err := h.DB.First(&u, uid).Error; err != nil {
		c.JSON(404, gin.H{"error": "not_found"})
		return
	}
	c.JSON(200, gin.H{"id": u.ID, "name": u.Name, "email": u.Email})
}
