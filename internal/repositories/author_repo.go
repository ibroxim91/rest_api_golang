package repositories

import (
    "gorm.io/gorm"
    "rest_api_golang/internal/models"
)

type AuthorRepo struct{ db *gorm.DB }

func NewAuthorRepo(db *gorm.DB) *AuthorRepo { return &AuthorRepo{db: db} }

func (r *AuthorRepo) Create(a *models.Author) error { return r.db.Create(a).Error }

func (r *AuthorRepo) List() ([]models.Author, error) {
    var authors []models.Author
    err := r.db.Preload("Books").Find(&authors).Error
    return authors, err
}
