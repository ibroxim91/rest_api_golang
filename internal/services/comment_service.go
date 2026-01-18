package services

import (
    "rest_api_golang/internal/models"
    "rest_api_golang/internal/repositories"
)

type CommentService struct{ repo *repositories.CommentRepo }

func NewCommentService(r *repositories.CommentRepo) *CommentService { return &CommentService{repo: r} }

func (s *CommentService) Create(bookID, userID uint, content string) error {
    return s.repo.Create(&models.Comment{BookID: bookID, UserID: userID, Content: content})
}

func (s *CommentService) ListByBook(bookID uint) ([]models.Comment, error) {
    return s.repo.ListByBook(bookID)
}
