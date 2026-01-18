package services

import (
	"rest_api_golang/internal/models"
	"rest_api_golang/internal/repositories"
)

type AuthorService struct{ repo *repositories.AuthorRepo }

func NewAuthorService(r *repositories.AuthorRepo) *AuthorService { return &AuthorService{repo: r} }

func (s *AuthorService) Create(name, bio string) error {
	return s.repo.Create(&models.Author{Name: name, Bio: bio})
}

func (s *AuthorService) List() ([]models.Author, error) { return s.repo.List() }
