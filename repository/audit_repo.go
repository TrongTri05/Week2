package repository

import (
	"BT_Week2/models"

	"gorm.io/gorm"
)

type AuditRepo interface {
	Create(a *models.AuditLog) error
	ListRecent(limit int) ([]models.AuditLog, error)
}

type auditRepo struct{ db *gorm.DB }

func NewAuditRepo(db *gorm.DB) AuditRepo { return &auditRepo{db: db} }

func (r *auditRepo) Create(a *models.AuditLog) error { return r.db.Create(a).Error }
func (r *auditRepo) ListRecent(limit int) ([]models.AuditLog, error) {
	var arr []models.AuditLog
	if err := r.db.Order("timestamp desc").Limit(limit).Find(&arr).Error; err != nil {
		return nil, err
	}
	return arr, nil
}
