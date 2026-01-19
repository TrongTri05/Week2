package services

import (
	"fmt"
	"strings"
	"time"

	"BT_Week2/models"

	"BT_Week2/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  repository.UserRepo
	jwtSecret string
	ttl       time.Duration
}

func NewAuthService(u repository.UserRepo, secret string) *AuthService {
	return &AuthService{userRepo: u, jwtSecret: secret, ttl: time.Hour * 24}
}

func (s *AuthService) Register(username, email, password string) (*models.User, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &models.User{
		ID:        uuid.New(),
		Username:  username,
		Email:     email,
		Password:  string(h),
		Role:      "user",
		CreatedAt: time.Now(),
	}

	if err := s.userRepo.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Login(email, password string) (string, *models.User, error) {
	u, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", nil, err
	}

	userIDStr := strings.ToLower(UUIDToDBString(u.ID))

	// create token
	claims := jwt.MapClaims{
		"user_id": userIDStr, // dùng string chuẩn DB
		"role":    u.Role,
		"exp":     time.Now().Add(s.ttl).Unix(),
	}

	tkn := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tkn.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return signed, u, nil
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
