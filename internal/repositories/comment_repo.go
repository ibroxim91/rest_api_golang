// internal/repositories/comment_repo.go
package repositories

import (
    "gorm.io/gorm"
    "rest_api_golang/internal/models"
)

type CommentRepo struct{ db *gorm.DB }

func NewCommentRepo(db *gorm.DB) *CommentRepo { return &CommentRepo{db: db} }

func (r *CommentRepo) Create(c *models.Comment) error { return r.db.Create(c).Error }

func (r *CommentRepo) ListByBook(bookID uint) ([]models.Comment, error) {
    var comments []models.Comment
    err := r.db.Where("book_id = ?", bookID).Preload("User").Find(&comments).Error
    return comments, err
}
