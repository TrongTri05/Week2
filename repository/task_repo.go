package repository

import (
	"BT_Week2/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskRepo interface {
	Create(t *models.Task) error
	GetByID(id uuid.UUID) (*models.Task, error)
	List(offset, limit int, owner *uuid.UUID) ([]models.Task, error)
	Update(t *models.Task) error
	Delete(id uuid.UUID) error
}

type taskRepo struct {
	db *gorm.DB
}

func NewTaskRepo(db *gorm.DB) TaskRepo { return &taskRepo{db: db} }

func (r *taskRepo) Create(t *models.Task) error { return r.db.Create(t).Error }
func (r *taskRepo) GetByID(id uuid.UUID) (*models.Task, error) {
	var t models.Task
	if err := r.db.First(&t, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *taskRepo) List(offset, limit int, owner *uuid.UUID) ([]models.Task, error) {
	var arr []models.Task
	q := r.db.Order("created_at desc").Offset(offset).Limit(limit)
	if owner != nil {
		q = q.Where("owner_id = ?", *owner)
	}
	if err := q.Find(&arr).Error; err != nil {
		return nil, err
	}
	return arr, nil
}

func (r *taskRepo) Update(t *models.Task) error { return r.db.Save(t).Error }
func (r *taskRepo) Delete(id uuid.UUID) error   { return r.db.Delete(&models.Task{}, "id = ?", id).Error }
