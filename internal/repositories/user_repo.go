package repositories

import (
    "gorm.io/gorm"
    "rest_api_golang/internal/models"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(u *models.User) error { 
	return r.db.Create(u).Error 
}

func (r *UserRepo) FindByEmail(email string) (*models.User, error) {
    var u models.User
    err := r.db.Where("email = ?", email).First(&u).Error
    return &u, err
}
