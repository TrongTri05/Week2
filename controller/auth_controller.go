package controller

import (
	"BT_Week2/config"
	"BT_Week2/models"
	"BT_Week2/repository"
	"BT_Week2/services"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthController struct {
	service   *services.AuthService
	userRepo  repository.UserRepo
	auditRepo repository.AuditRepo
}

func NewAuthController(u repository.UserRepo, a repository.AuditRepo, cfg *config.Config) *AuthController {
	return &AuthController{service: services.NewAuthService(u, cfg.JWTSecret), userRepo: u, auditRepo: a}
}

func (ctr *AuthController) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	u, err := ctr.service.Register(req.Username, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Audit log (ID là string)
	ctr.audit(u.ID, "register", "user", "")

	c.JSON(http.StatusCreated, gin.H{
		"id":       u.ID,
		"username": u.Username,
		"email":    u.Email,
	})
}

func (ctr *AuthController) Login(c *gin.Context) {
	var req struct{ Email, Password string }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, u, err := ctr.service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	ctr.audit(u.ID, "login", "user", "")

	userIDStr := strings.ToLower(UUIDToDBString(u.ID))

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":       userIDStr,
			"username": u.Username,
			"role":     u.Role,
		},
	})
}

func (ctr *AuthController) audit(userID uuid.UUID, action, resource, meta string) {
	log := &models.AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		Timestamp: time.Now(),
		Meta:      meta,
	}
	_ = ctr.auditRepo.Create(log)
}

func MakeListUsersHandler(userRepo repository.UserRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := userRepo.List()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, users)
	}
}

func MakeListAuditHandler(a repository.AuditRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		logs, err := a.ListRecent(200)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, logs)
	}
}
func UUIDToDBString(u uuid.UUID) string {
	b := u[:]
	return fmt.Sprintf("%02X%02X%02X%02X-%02X%02X-%02X%02X-%02X%02X-%02X%02X%02X%02X%02X%02X",
		b[3], b[2], b[1], b[0],
		b[5], b[4],
		b[7], b[6],
		b[8], b[9],
		b[10], b[11], b[12], b[13], b[14], b[15],
	)
}
