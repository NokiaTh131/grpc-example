package repository

import (
	"user-service/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id uint32) (*model.User, error) {
	var user model.User
	err := r.db.Select("id", "name", "email").First(&user, id).Error
	return &user, err
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) DeleteByID(id uint32) error {
	return r.db.Delete(&model.User{}, id).Error
}
