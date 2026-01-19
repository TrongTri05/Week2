package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	Username  string    `gorm:"size:100;uniqueIndex" json:"username"`
	Email     string    `gorm:"size:200;uniqueIndex" json:"email"`
	Password  string    `gorm:"size:200" json:"-"`
	Role      string    `gorm:"size:50;default:user" json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
