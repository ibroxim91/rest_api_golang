// internal/repositories/book_repo.go
package repositories

import (
    "gorm.io/gorm"
    "rest_api_golang/internal/models"
)

type BookRepo struct{ db *gorm.DB }

func NewBookRepo(db *gorm.DB) *BookRepo { return &BookRepo{db: db} }

func (r *BookRepo) Create(b *models.Book) error { return r.db.Create(b).Error }

func (r *BookRepo) List() ([]models.Book, error) {
    var books []models.Book
    err := r.db.Preload("Author").Preload("Comments").Find(&books).Error
    return books, err
}
