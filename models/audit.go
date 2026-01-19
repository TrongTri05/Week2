package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID        uuid.UUID `gorm:"type:uniqueidentifier;primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:char(36);index" json:"user_id,omitempty"`
	Action    string    `gorm:"size:200" json:"action"`
	Resource  string    `gorm:"size:200" json:"resource"`
	Timestamp time.Time `gorm:"autoCreateTime" json:"timestamp"`
	Meta      string    `gorm:"type:nvarchar(max)" json:"meta,omitempty"`
}
