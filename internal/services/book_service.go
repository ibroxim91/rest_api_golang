package services

import (
    "rest_api_golang/internal/models"
    "rest_api_golang/internal/repositories"
)

type BookService struct{ repo *repositories.BookRepo }

func NewBookService(r *repositories.BookRepo) *BookService { return &BookService{repo: r} }

func (s *BookService) Create(title string, authorID uint) error {
    return s.repo.Create(&models.Book{Title: title, AuthorID: authorID})
}

func (s *BookService) List() ([]models.Book, error) { return s.repo.List() }
