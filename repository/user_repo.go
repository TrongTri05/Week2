package repository

import (
	"BT_Week2/models"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepo interface {
	Create(u *models.User) error
	FindByEmail(email string) (*models.User, error)
	FindByID(id uuid.UUID) (*models.User, error)
	FindByIDString(id string) (*models.User, error) // new method
	List() ([]models.User, error)
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepo {
	return &userRepo{db: db}
}

func (r *userRepo) Create(u *models.User) error {
	return r.db.Create(u).Error
}

func (r *userRepo) FindByEmail(email string) (*models.User, error) {
	var u models.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByID(id uuid.UUID) (*models.User, error) {
	return r.FindByIDString(id.String())
}

func (r *userRepo) FindByIDString(id string) (*models.User, error) {
	var u models.User
	idUpper := strings.ToUpper(id)
	if err := r.db.Where("CONVERT(varchar(36), id) = ?", idUpper).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) List() ([]models.User, error) {
	var arr []models.User
	if err := r.db.Order("created_at desc").Find(&arr).Error; err != nil {
		return nil, err
	}
	return arr, nil
}
