package models

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID          uuid.UUID `gorm:"type:uniqueidentifier;primaryKey" json:"id"`
	Title       string    `gorm:"size:255" json:"title"`
	Description string    `gorm:"type:nvarchar(max)" json:"description"`
	Completed   bool      `json:"completed"`
	OwnerID     uuid.UUID `gorm:"type:uniqueidentifier;index" json:"owner_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
